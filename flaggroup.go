// Package flaggroup provides grouped flag display for cobra commands.
package flaggroup

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// Version is the current release version.
const Version = "0.1.0"

// group defines a group of flags with a name.
type group struct {
	Name  string
	Flags []string
}

// groups stores the group definitions for each command.
var groups = make(map[*cobra.Command][]group)

// defaultGroupName is the name for ungrouped flags.
var defaultGroupName = "Additional Flags"

// collectAllFlags gathers all non-hidden flags (local + inherited) for a command.
func collectAllFlags(cmd *cobra.Command) []*pflag.Flag {
	var result []*pflag.Flag
	seen := make(map[string]bool)

	addFlags := func(fs *pflag.FlagSet) {
		fs.VisitAll(func(f *pflag.Flag) {
			if f.Hidden || seen[f.Name] {
				return
			}
			seen[f.Name] = true
			result = append(result, f)
		})
	}

	// Local flags first, then inherited (persistent from parents)
	addFlags(cmd.LocalFlags())
	addFlags(cmd.InheritedFlags())

	return result
}

// formatGroups formats all flag groups for a command using cobra's built-in FlagUsages.
func formatGroups(cmd *cobra.Command) string {
	cmdGroups := groups[cmd]

	// Build group order (same-name groups are already merged by Add)
	var order []string
	seenName := make(map[string]bool)
	for _, g := range cmdGroups {
		if !seenName[g.Name] {
			order = append(order, g.Name)
			seenName[g.Name] = true
		}
	}

	// Collect grouped flags for quick lookup
	groupedFlags := make(map[string]bool)
	for _, g := range cmdGroups {
		for _, name := range g.Flags {
			groupedFlags[name] = true
		}
	}

	// Collect ALL flags (local + inherited)
	allFlags := collectAllFlags(cmd)

	// Find ungrouped flags
	var ungrouped []string
	for _, f := range allFlags {
		if !groupedFlags[f.Name] {
			ungrouped = append(ungrouped, f.Name)
		}
	}

	// Build one FlagSet with ALL flags and call FlagUsages() once.
	// This ensures global alignment (padding) across all groups.
	fs := pflag.NewFlagSet("all", pflag.ContinueOnError)
	fs.SortFlags = false
	for _, f := range allFlags {
		fs.AddFlag(f)
	}

	// FlagUsages() output lines are in the same order as VisitAll traversal,
	// but a single flag may produce multiple lines if its usage contains newlines.
	// Continuation lines are indented further than the flag line (aligned with
	// the description text), so we use indent depth to distinguish them.
	usageLines := strings.Split(strings.TrimRight(fs.FlagUsages(), "\n"), "\n")
	flagUsageMap := make(map[string]string)
	i := 0
	// Determine the indent of flag-start lines from the first line.
	flagIndent := 0
	if len(usageLines) > 0 {
		flagIndent = len(usageLines[0]) - len(strings.TrimLeft(usageLines[0], " \t"))
	}
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		if i >= len(usageLines) {
			return
		}
		start := i
		i++
		for i < len(usageLines) {
			indent := len(usageLines[i]) - len(strings.TrimLeft(usageLines[i], " \t"))
			if indent <= flagIndent {
				break
			}
			i++
		}
		flagUsageMap[f.Name] = strings.Join(usageLines[start:i], "\n")
	})

	// Build output by group
	var b strings.Builder

	for i, groupName := range order {
		if i > 0 {
			b.WriteString("\n")
		}
		b.WriteString(fmt.Sprintf("%s:\n", groupName))
		for _, g := range cmdGroups {
			if g.Name == groupName {
				for _, name := range g.Flags {
					if line, ok := flagUsageMap[name]; ok {
						b.WriteString(line + "\n")
					}
				}
				break
			}
		}
	}

	if len(ungrouped) > 0 {
		if len(order) > 0 {
			b.WriteString("\n")
		}
		b.WriteString(fmt.Sprintf("%s:\n", defaultGroupName))
		for _, name := range ungrouped {
			if line, ok := flagUsageMap[name]; ok {
				b.WriteString(line + "\n")
			}
		}
	}

	return strings.TrimRight(b.String(), "\n")
}

// SetDefaultGroupName sets the name for ungrouped flags. Default is "Additional Flags".
func SetDefaultGroupName(name string) {
	defaultGroupName = name
}

// Add adds flags to a named group on cmd. Same-name groups merge; same-group duplicates are skipped.
// Returns error if a flag doesn't exist or is already in another group.
func Add(cmd *cobra.Command, groupName string, flags ...string) error {
	// Validate that all flags exist on the command
	for _, name := range flags {
		if cmd.LocalFlags().Lookup(name) == nil && cmd.InheritedFlags().Lookup(name) == nil {
			return fmt.Errorf("flaggroup: flag %q not found on command %q", name, cmd.Use)
		}
	}

	// Check that no flag is already assigned to a different group
	for _, name := range flags {
		for _, g := range groups[cmd] {
			if g.Name == groupName {
				continue
			}
			for _, f := range g.Flags {
				if f == name {
					return fmt.Errorf("flaggroup: flag %q already in group %q", name, g.Name)
				}
			}
		}
	}

	// Find or create the group for this cmd+groupName
	var grp *group
	for i := range groups[cmd] {
		if groups[cmd][i].Name == groupName {
			grp = &groups[cmd][i]
			break
		}
	}
	if grp == nil {
		groups[cmd] = append(groups[cmd], group{Name: groupName})
		grp = &groups[cmd][len(groups[cmd])-1]
	}

	// Append flags, skipping duplicates within the same group
	existing := make(map[string]bool, len(grp.Flags))
	for _, name := range grp.Flags {
		existing[name] = true
	}
	for _, name := range flags {
		if !existing[name] {
			grp.Flags = append(grp.Flags, name)
			existing[name] = true
		}
	}

	return nil
}

// MustAdd is like Add but panics on error.
func MustAdd(cmd *cobra.Command, groupName string, flags ...string) {
	if err := Add(cmd, groupName, flags...); err != nil {
		panic(err)
	}
}

// Patch patches cmd's usage template to render grouped flags. Returns error if template cannot be patched.
func Patch(cmd *cobra.Command) error {
	tmpl := cmd.UsageTemplate()

	// Already patched, skip
	if strings.Contains(tmpl, "{{flagGroups .}}") {
		return nil
	}

	const oldPattern = "Flags:\n{{.LocalFlags.FlagUsages | trimTrailingWhitespaces}}"
	if !strings.Contains(tmpl, oldPattern) {
		return fmt.Errorf("flaggroup: cannot patch usage template, 'Flags:' section not found")
	}
	tmpl = strings.Replace(tmpl, oldPattern, "{{flagGroups .}}", 1)

	// Remove the inherited flags section since we handle all flags together
	const inheritedPattern = "{{if .HasAvailableInheritedFlags}}\n\nGlobal Flags:\n{{.InheritedFlags.FlagUsages | trimTrailingWhitespaces}}{{end}}"
	tmpl = strings.Replace(tmpl, inheritedPattern, "", 1)

	cmd.SetUsageTemplate(tmpl)
	return nil
}

// MustPatch is like Patch but panics on error or if no groups are defined.
func MustPatch(cmd *cobra.Command) {
	// Check if any groups were defined for this command
	cmdGroups := groups[cmd]
	if len(cmdGroups) == 0 {
		panic("flaggroup: no groups defined for command, call Add() before MustPatch()")
	}

	if err := Patch(cmd); err != nil {
		panic(err)
	}
}

// init registers the template function.
func init() {
	cobra.AddTemplateFunc("flagGroups", formatGroups)
}
