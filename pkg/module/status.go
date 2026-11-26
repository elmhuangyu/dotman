package module

import (
	"crypto/sha1"
	"fmt"
	"os"
	"path/filepath"
	"sort"

	"github.com/elmhuangyu/dotman/pkg/config"
	"github.com/elmhuangyu/dotman/pkg/module/template"
	dotmanState "github.com/elmhuangyu/dotman/pkg/state"
)

// StatusKind describes the synchronization state of a dotfile entry.
type StatusKind string

const (
	StatusLinked   StatusKind = "linked"
	StatusUnlinked StatusKind = "unlinked"
	StatusDrifted  StatusKind = "drifted"
	StatusModified StatusKind = "modified"
	StatusStale    StatusKind = "stale"
)

// FileStatus represents the status of a single configured or tracked file.
type FileStatus struct {
	Module string
	Source string
	Target string
	Status StatusKind
	Detail string
}

// StatusReport summarizes the status of all modules and tracked state entries.
type StatusReport struct {
	Entries  []FileStatus
	HasDrift bool
}

// CheckStatus inspects each configured module's files and state entries to report
// linked, unlinked, drifted, modified, and stale entries.
func CheckStatus(modules []config.ModuleConfig, vars map[string]string, stateFile *dotmanState.StateFile, renderer template.TemplateRenderer) (*StatusReport, error) {
	if renderer == nil {
		renderer = template.NewRenderer()
	}

	ownedByTarget := make(map[string]*dotmanState.FileMapping)
	if stateFile != nil {
		for idx := range stateFile.Files {
			if abs, err := filepath.Abs(stateFile.Files[idx].Target); err == nil {
				ownedByTarget[abs] = &stateFile.Files[idx]
			}
		}
	}

	report := &StatusReport{}
	configuredPairs := make(map[string]bool)

	for _, mod := range modules {
		modName := filepath.Base(mod.Dir)
		mapping, err := BuildFileMapping([]config.ModuleConfig{mod})
		if err != nil {
			return nil, fmt.Errorf("failed to build mapping for module %s: %w", modName, err)
		}

		all := mapping.GetAllMappings()
		sources := make([]string, 0, len(all))
		for src := range all {
			sources = append(sources, src)
		}
		sort.Strings(sources)

		for _, src := range sources {
			tgt := all[src]
			absSrc, _ := filepath.Abs(src)
			absTgt, _ := filepath.Abs(tgt)
			configuredPairs[absSrc+"\x00"+absTgt] = true

			entry := checkTargetStatus(modName, src, tgt, mapping.IsTemplate(src), vars, ownedByTarget[absTgt], renderer)
			if entry.Status != StatusLinked {
				report.HasDrift = true
			}
			report.Entries = append(report.Entries, entry)
		}
	}

	if stateFile != nil {
		for _, m := range stateFile.Files {
			absSrc, _ := filepath.Abs(m.Source)
			absTgt, _ := filepath.Abs(m.Target)
			if configuredPairs[absSrc+"\x00"+absTgt] {
				continue
			}
			report.HasDrift = true
			report.Entries = append(report.Entries, FileStatus{
				Module: "(state)",
				Source: m.Source,
				Target: m.Target,
				Status: StatusStale,
				Detail: "tracked in state but no longer configured",
			})
		}
	}

	return report, nil
}

func checkTargetStatus(modName, source, target string, isTemplate bool, vars map[string]string, owned *dotmanState.FileMapping, renderer template.TemplateRenderer) FileStatus {
	info, err := os.Lstat(target)
	if os.IsNotExist(err) {
		return FileStatus{
			Module: modName,
			Source: source,
			Target: target,
			Status: StatusUnlinked,
			Detail: "target does not exist",
		}
	}
	if err != nil {
		return FileStatus{
			Module: modName,
			Source: source,
			Target: target,
			Status: StatusDrifted,
			Detail: fmt.Sprintf("failed to stat target: %v", err),
		}
	}

	if isTemplate {
		if !info.Mode().IsRegular() {
			return FileStatus{
				Module: modName,
				Source: source,
				Target: target,
				Status: StatusDrifted,
				Detail: "target exists but is not a regular file",
			}
		}
		currentSHA1, err := dotmanState.CalculateSHA1(target)
		if err != nil {
			return FileStatus{
				Module: modName,
				Source: source,
				Target: target,
				Status: StatusModified,
				Detail: fmt.Sprintf("failed to hash target: %v", err),
			}
		}
		if owned != nil && owned.SHA1 != "" && owned.SHA1 != currentSHA1 {
			return FileStatus{
				Module: modName,
				Source: source,
				Target: target,
				Status: StatusModified,
				Detail: "generated file was modified on disk",
			}
		}
		rendered, err := renderer.Render(source, vars)
		if err != nil {
			return FileStatus{
				Module: modName,
				Source: source,
				Target: target,
				Status: StatusModified,
				Detail: fmt.Sprintf("failed to render template: %v", err),
			}
		}
		if fmt.Sprintf("%x", sha1.Sum(rendered)) != currentSHA1 {
			return FileStatus{
				Module: modName,
				Source: source,
				Target: target,
				Status: StatusModified,
				Detail: "generated file differs from rendered template",
			}
		}
		return FileStatus{
			Module: modName,
			Source: source,
			Target: target,
			Status: StatusLinked,
			Detail: "generated file is up to date",
		}
	}

	if info.Mode()&os.ModeSymlink == 0 {
		return FileStatus{
			Module: modName,
			Source: source,
			Target: target,
			Status: StatusDrifted,
			Detail: "target exists as a regular file instead of symlink",
		}
	}

	linkTarget, err := os.Readlink(target)
	if err != nil {
		return FileStatus{
			Module: modName,
			Source: source,
			Target: target,
			Status: StatusDrifted,
			Detail: fmt.Sprintf("failed to read symlink: %v", err),
		}
	}
	if !filepath.IsAbs(linkTarget) {
		linkTarget = filepath.Join(filepath.Dir(target), linkTarget)
	}
	absLinkTarget, err := filepath.Abs(linkTarget)
	if err != nil {
		absLinkTarget = linkTarget
	}
	absSource, err := filepath.Abs(source)
	if err != nil {
		absSource = source
	}

	if absLinkTarget != absSource {
		return FileStatus{
			Module: modName,
			Source: source,
			Target: target,
			Status: StatusDrifted,
			Detail: fmt.Sprintf("symlink points to %s", linkTarget),
		}
	}

	return FileStatus{
		Module: modName,
		Source: source,
		Target: target,
		Status: StatusLinked,
		Detail: "symlink is up to date",
	}
}
