package flaggroup

import (
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestFormatGroupsWithNewlineInUsage(t *testing.T) {
	// Reset global state
	groups = make(map[*cobra.Command][]group)
	defaultGroupName = "Additional Flags"

	cmd := &cobra.Command{
		Use: "test",
	}
	cmd.Flags().String("foo", "", "This is a\nmultiline description")
	cmd.Flags().Int("bar", 0, "A simple flag")
	cmd.Flags().Bool("baz", false, "Another simple flag")

	MustAdd(cmd, "Group A", "foo", "bar")
	MustPatch(cmd)

	output := formatGroups(cmd)

	// The output should contain the group header
	if !strings.Contains(output, "Group A:") {
		t.Errorf("expected group header 'Group A:' in output, got:\n%s", output)
	}

	// The multiline description for --foo should be fully present
	if !strings.Contains(output, "multiline description") {
		t.Errorf("expected multiline description content in output, got:\n%s", output)
	}

	// --bar should appear after --foo's full description, not interleaved
	fooIdx := strings.Index(output, "--foo")
	barIdx := strings.Index(output, "--bar")
	if fooIdx == -1 || barIdx == -1 {
		t.Fatalf("expected both --foo and --bar in output, got:\n%s", output)
	}
	if barIdx < fooIdx {
		t.Errorf("--bar appeared before --foo in output:\n%s", output)
	}

	// --baz should be in "Additional Flags" section
	if !strings.Contains(output, "Additional Flags:") {
		t.Errorf("expected 'Additional Flags:' header in output, got:\n%s", output)
	}
	if !strings.Contains(output, "--baz") {
		t.Errorf("expected --baz in output, got:\n%s", output)
	}
}

func TestFormatGroupsWithDashDashInDescription(t *testing.T) {
	// Reset global state
	groups = make(map[*cobra.Command][]group)
	defaultGroupName = "Additional Flags"

	cmd := &cobra.Command{
		Use: "test",
	}
	cmd.Flags().String("foo", "", "Line one\nUse --bar for something")
	cmd.Flags().Int("bar", 0, "A simple flag")

	MustAdd(cmd, "Group A", "foo", "bar")
	MustPatch(cmd)

	output := formatGroups(cmd)

	// The description containing --bar should be fully present under --foo
	if !strings.Contains(output, "Use --bar for something") {
		t.Errorf("expected '--bar' in description under --foo, got:\n%s", output)
	}

	// --bar flag itself should still appear as a separate flag after --foo
	fooIdx := strings.Index(output, "--foo")
	barFlagIdx := strings.Index(output, "--bar int")
	if fooIdx == -1 || barFlagIdx == -1 {
		t.Fatalf("expected both --foo and --bar int in output, got:\n%s", output)
	}
	if barFlagIdx < fooIdx {
		t.Errorf("--bar flag appeared before --foo in output:\n%s", output)
	}

	// The description's --bar should come before the actual --bar flag line
	descBarIdx := strings.Index(output, "Use --bar for something")
	if descBarIdx > barFlagIdx {
		t.Errorf("description --bar appeared after flag --bar, wrong order:\n%s", output)
	}
}

func TestFormatGroupsNoNewlineInUsage(t *testing.T) {
	// Reset global state
	groups = make(map[*cobra.Command][]group)
	defaultGroupName = "Additional Flags"

	cmd := &cobra.Command{
		Use: "test",
	}
	cmd.Flags().String("name", "", "Your name")
	cmd.Flags().Int("age", 0, "Your age")

	MustAdd(cmd, "Info", "name", "age")
	MustPatch(cmd)

	output := formatGroups(cmd)

	if !strings.Contains(output, "Info:") {
		t.Errorf("expected group header 'Info:' in output, got:\n%s", output)
	}
	if !strings.Contains(output, "--name") {
		t.Errorf("expected --name in output, got:\n%s", output)
	}
	if !strings.Contains(output, "--age") {
		t.Errorf("expected --age in output, got:\n%s", output)
	}
}
