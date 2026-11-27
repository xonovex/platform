package workflow_test

import (
	"slices"
	"testing"

	"github.com/xonovex/platform/packages/library/shared-workflow-go/pkg/workflow"
)

func TestReadKeysHoldEveryDocumentType(t *testing.T) {
	read := workflow.ReadKeys()
	types := make([]string, 0, len(read))
	for _, document := range read {
		types = append(types, document.Type)
		if document.Schema == "" || len(document.Keys) == 0 || document.Keys[0] != "type" {
			t.Errorf("%s: schema %q keys %v", document.Type, document.Schema, document.Keys)
		}
		if !slices.Contains(document.Keys, "schema") {
			t.Errorf("%s: the keys omit schema", document.Type)
		}
	}
	want := []string{
		"Workflow Close-out Record", "Workflow Commit Message", "Workflow Critique", "Workflow Decision", "Workflow Implementation Notes",
		"Workflow Inline Comment", "Workflow Log Entry", "Workflow Plan", "Workflow Pull Request Description", "Workflow Research",
		"Workflow Roadmap", "Workflow Verdict", "Workflow Work Item",
	}
	if !slices.Equal(types, want) {
		t.Errorf("types %v, want %v", types, want)
	}
}

func TestReadKeysAreACopy(t *testing.T) {
	first := workflow.ReadKeys()
	first[0].Keys[0] = "changed"
	first[0].Type = "changed"
	if again := workflow.ReadKeys(); again[0].Keys[0] != "type" || again[0].Type == "changed" {
		t.Errorf("a caller changed the list: %v", again[0])
	}
}

func TestReadKeysHoldTheKeysOfTheRestatedSet(t *testing.T) {
	listed := map[string][]string{}
	for _, document := range workflow.ReadKeys() {
		listed[document.Type] = document.Keys
	}
	want := map[string][]string{
		"Workflow Plan":                 {"success_criteria", "success_criteria[].id", "success_criteria[].text"},
		"Workflow Decision":             {"answers", "answers[].research", "answers[].question", "accepts", "accepts[].work", "accepts[].criterion"},
		"Workflow Log Entry":            {"dispositions[].source", "dispositions[].item", "dispositions[].disposition", "dispositions[].rationale", "dispositions[].touched"},
		"Workflow Critique":             {"findings[].review", "findings[].pass", "findings[].severity", "findings[].confidence"},
		"Workflow Research":             {"page_corrections[].id", "page_corrections[].page", "page_corrections[].text"},
		"Workflow Close-out Record":     {"source", "criteria[].success_criterion", "criteria[].gate", "criteria[].owner", "blockers[].gates", "register[].recorded", "seeds[].title"},
		"Workflow Verdict":              {"worktree_hash_method", "change_hash", "change_hash_method"},
		"Workflow Implementation Notes": {"self_check[].criterion", "self_check[].result"},
		"Workflow Inline Comment":       {"decision"},
		"Workflow Roadmap":              {"changes[].bundle", "changes[].depends_on"},
	}
	for name, keys := range want {
		for _, key := range keys {
			if !slices.Contains(listed[name], key) {
				t.Errorf("%s: the list omits %s", name, key)
			}
		}
	}
}
