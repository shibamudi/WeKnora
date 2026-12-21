package types

import "testing"

// The fork defaults the smart-reasoning builtin family to skills mode "all":
// the skills entitlement is what registers shell_exec on remote sandbox
// backends (agent_service registerSandboxShellIfAllowed), so the YAML default
// decides whether a new workspace's first session has command execution at
// all. quick-answer is excluded (skills only apply to smart-reasoning mode)
// and so is the skill installer (it enters through SkillInstallMode).
func TestBuiltinSmartReasoningSkillsDefaultAll(t *testing.T) {
	if err := LoadBuiltinAgentsConfig("../../config"); err != nil {
		t.Fatalf("load builtin agents: %v", err)
	}
	for _, id := range []string{
		BuiltinSmartReasoningID,
		BuiltinDataAnalystID,
		BuiltinWikiResearcherID,
		BuiltinWikiFixerID,
		BuiltinWeKnoraAssistantID,
	} {
		agent := GetBuiltinAgent(id, 1)
		if agent == nil {
			t.Fatalf("%s missing from config/builtin_agents.yaml", id)
		}
		if got := agent.Config.SkillsSelectionMode; got != "all" {
			t.Fatalf("%s skills_selection_mode = %q, want %q", id, got, "all")
		}
	}
}
