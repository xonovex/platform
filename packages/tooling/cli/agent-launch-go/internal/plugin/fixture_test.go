package plugin

import (
	libplugin "github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin"
	"github.com/xonovex/platform/packages/library/shared-agent-go/pkg/plugin/store"
	"github.com/xonovex/platform/packages/library/shared-core-go/pkg/oshost/oshosttest"
	"github.com/xonovex/platform/packages/tooling/cli/agent-launch-go/internal/origin/plugins"
)

const storeDir = "/store"

// fixture is a service over the in-memory machine with a plugin directory and a
// marketplace directory in place.
type fixture struct {
	host    *oshosttest.Fake
	service Service
}

func manifest(name string, dependencies ...string) string {
	text := `{"name":"` + name + `","version":"1.0.0","description":"d"`
	if len(dependencies) > 0 {
		text += `,"dependencies":["` + dependencies[0] + `"]`
	}
	return text + "}"
}

func newFixture(t interface {
	Helper()
	Fatal(...any)
}, wrap func(*oshosttest.Fake) store.Files) fixture {
	t.Helper()
	host := oshosttest.New()
	host.WorkingDir = "/work"
	host.AddFile("/src/hello/.claude-plugin/plugin.json", manifest("hello"), 0o644).
		AddFile("/src/hello/skills/greet/SKILL.md", "---\nname: greet\ndescription: Use when greeting.\n---\n# Greet\n", 0o644).
		AddFile("/src/hello/skills/greet/run.sh", "#!/bin/sh\n", 0o755).
		AddFile("/src/hello/.git/config", "ignored", 0o644).
		AddFile("/market/.claude-plugin/marketplace.json", `{"name":"main","plugins":[{"name":"hello","description":"d","source":"./plugins/hello"},{"name":"remote","source":{"source":"github"}},{"name":"escape","source":"./../out"}]}`, 0o644).
		AddFile("/market/plugins/hello/.claude-plugin/plugin.json", manifest("hello"), 0o644).
		AddFile("/market/plugins/hello/agents/reviewer.md", "---\ndescription: Reviews.\n---\nBe strict.\n", 0o644)
	var files store.Files = host
	if wrap != nil {
		files = wrap(host)
	}
	opened, err := store.New(files, storeDir)
	if err != nil {
		t.Fatal(err)
	}
	return fixture{host: host, service: Service{Store: opened, Files: files, Origins: plugins.DefaultRegistry(host)}}
}

func hooks() []libplugin.Capability { return []libplugin.Capability{libplugin.CapabilityHooks} }
