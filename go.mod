module github.com/massn/ManualAccounter

go 1.15

replace github.com/massn/ManualAccounter/pkg/chart => ./pkg/chart

replace github.com/massn/ManualAccounter/pkg/json => ./pkg/json

require (
	github.com/go-echarts/go-echarts/v2 v2.2.3 // indirect
	github.com/kr/text v0.2.0 // indirect
	github.com/massn/ManualAccounter/pkg/chart v0.0.0-00010101000000-000000000000
	github.com/niemeyer/pretty v0.0.0-20200227124842-a10e7caefd8e // indirect
	github.com/stretchr/testify v1.8.1 // indirect
	gopkg.in/check.v1 v1.0.0-20200227125254-8fa46927fb4f // indirect
)
