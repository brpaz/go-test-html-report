## {{.Title}}

{{if .Failed}}❌ Failed{{else}}✅ Passed{{end}}

| Total | Passed | Failed | Skipped | Duration |
| ----- | ------ | ------ | ------- | -------- |
| {{.TotalTests}} | {{.PassedTests}} | {{.FailedTests}} | {{.SkippedTests}} | {{formatDuration .TotalDuration}} |
{{range $suite := .Suites}}{{if .FailedOutsideTests}}
### ❌ {{.Name}}

~~~~
{{range .Output}}{{.}}
{{end}}~~~~
{{end}}{{range .TestCases}}{{if eq .Status "fail"}}
<details><summary>❌ {{$suite.Name}}: {{html .Name}}</summary>

~~~~
{{range .Output}}{{.}}
{{end}}~~~~

</details>
{{end}}{{end}}{{end}}{{if .Other}}
### Other output

~~~~
{{range .Other}}{{.}}
{{end}}~~~~
{{end}}
