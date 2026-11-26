package module

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/module/template"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

func TestCheckStatus(t *testing.T) {
	t.Setenv("XDG_STATE_HOME", t.TempDir())
	tmp := t.TempDir()
	dotfilesDir := filepath.Join(tmp, "dotfiles")
	modDir := filepath.Join(dotfilesDir, "app")
	targetDir := filepath.Join(tmp, "target")
	require.NoError(t, os.MkdirAll(modDir, 0755))
	require.NoError(t, os.MkdirAll(targetDir, 0755))

	linkedSrc := filepath.Join(modDir, "linked.txt")
	unlinkedSrc := filepath.Join(modDir, "unlinked.txt")
	driftedSrc := filepath.Join(modDir, "drifted.txt")
	tmplSrc := filepath.Join(modDir, "cfg.dot-tmpl")
	require.NoError(t, os.WriteFile(linkedSrc, []byte("linked"), 0644))
	require.NoError(t, os.WriteFile(unlinkedSrc, []byte("unlinked"), 0644))
	require.NoError(t, os.WriteFile(driftedSrc, []byte("drifted"), 0644))
	require.NoError(t, os.WriteFile(tmplSrc, []byte("v={{.V}}"), 0644))

	modules := []config.ModuleConfig{{Dir: modDir, TargetDir: targetDir}}
	vars := map[string]string{"V": "1"}

	// Install all first so state is populated.
	res, err := installForTest(modules, vars, false, false, dotfilesDir)
	require.NoError(t, err)
	require.True(t, res.IsSuccess)

	statePath, err := dotmanState.StateFilePath(dotfilesDir)
	require.NoError(t, err)
	sf, err := dotmanState.LoadStateFile(statePath)
	require.NoError(t, err)

	// Clean run: everything is linked and HasDrift is false.
	cleanReport, err := CheckStatus(modules, vars, sf, template.NewRenderer())
	require.NoError(t, err)
	assert.False(t, cleanReport.HasDrift)
	require.Len(t, cleanReport.Entries, 4)
	for _, e := range cleanReport.Entries {
		assert.Equal(t, StatusLinked, e.Status)
	}

	// Introduce unlinked, drifted, modified template, and stale state entry.
	require.NoError(t, os.Remove(filepath.Join(targetDir, "unlinked.txt")))
	require.NoError(t, os.Remove(filepath.Join(targetDir, "drifted.txt")))
	require.NoError(t, os.WriteFile(filepath.Join(targetDir, "drifted.txt"), []byte("other"), 0644))
	require.NoError(t, os.WriteFile(filepath.Join(targetDir, "cfg"), []byte("v=edited"), 0644))
	sf.AddFileMapping(filepath.Join(modDir, "old.txt"), filepath.Join(targetDir, "old.txt"), dotmanState.TypeLink)

	report, err := CheckStatus(modules, vars, sf, template.NewRenderer())
	require.NoError(t, err)
	assert.True(t, report.HasDrift)

	byTarget := make(map[string]FileStatus)
	for _, e := range report.Entries {
		byTarget[filepath.Base(e.Target)] = e
	}
	assert.Equal(t, StatusLinked, byTarget["linked.txt"].Status)
	assert.Equal(t, StatusUnlinked, byTarget["unlinked.txt"].Status)
	assert.Equal(t, StatusDrifted, byTarget["drifted.txt"].Status)
	assert.Equal(t, StatusModified, byTarget["cfg"].Status)
	assert.Equal(t, StatusStale, byTarget["old.txt"].Status)
}
