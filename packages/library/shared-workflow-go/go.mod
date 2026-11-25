module github.com/xonovex/platform/packages/library/shared-workflow-go

go 1.27.0

replace github.com/xonovex/platform/packages/library/shared-core-go => ../shared-core-go

replace github.com/xonovex/platform/packages/library/shared-contract-go => ../shared-contract-go

require (
	github.com/xonovex/platform/packages/library/shared-contract-go v0.0.0-00010101000000-000000000000
	github.com/xonovex/platform/packages/library/shared-core-go v0.0.0-00010101000000-000000000000
	go.yaml.in/yaml/v3 v3.0.4
)
