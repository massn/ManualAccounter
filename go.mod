module github.com/massn/ManualAccounter

go 1.22

replace github.com/massn/ManualAccounter/pkg/chart => ./pkg/chart

replace github.com/massn/ManualAccounter/pkg/json => ./pkg/json

require github.com/massn/ManualAccounter/pkg/chart v0.0.0-00010101000000-000000000000

require (
	github.com/go-echarts/go-echarts/v2 v2.2.3 // indirect
	github.com/stretchr/testify v1.8.1 // indirect
)
