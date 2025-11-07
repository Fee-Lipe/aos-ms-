package formatters

import (
	"bytes"
	"fmt"
	"html/template"
	"reflect"
	"report-service/cmd/api/domain"
)

type HTMLFormatter struct{}

func NewHTMLFormatter() *HTMLFormatter {
	return &HTMLFormatter{}
}

func (f *HTMLFormatter) Format(data interface{}) ([]byte, string, error) {
	switch v := data.(type) {
	case []domain.User:
		return f.formatUsers(v)
	case *domain.User:
		return f.formatUsers([]domain.User{*v})
	case *domain.FullReport:
		return f.formatFullReport(v)
	case *domain.Statistics:
		return f.formatStatistics(v)
	default:
		return nil, "", fmt.Errorf("unsupported data type for HTML: %v", reflect.TypeOf(data))
	}
}

func (f *HTMLFormatter) formatUsers(users []domain.User) ([]byte, string, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Users Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background-color: #f5f5f5; }
        h1 { color: #333; }
        table { border-collapse: collapse; width: 100%; background-color: white; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        th, td { border: 1px solid #ddd; padding: 12px; text-align: left; }
        th { background-color: #4CAF50; color: white; }
        tr:nth-child(even) { background-color: #f2f2f2; }
        tr:hover { background-color: #e0e0e0; }
        .container { max-width: 1200px; margin: 0 auto; background-color: white; padding: 20px; border-radius: 8px; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Users Report</h1>
        <p>Total Users: {{.Count}}</p>
        <table>
            <thead>
                <tr>
                    <th>ID</th>
                    <th>Name</th>
                    <th>Email</th>
                </tr>
            </thead>
            <tbody>
                {{range .Users}}
                <tr>
                    <td>{{.ID}}</td>
                    <td>{{.Name}}</td>
                    <td>{{.Email}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>
    </div>
</body>
</html>
`

	t, err := template.New("users").Parse(tmpl)
	if err != nil {
		return nil, "", err
	}

	var buf bytes.Buffer
	data := map[string]interface{}{
		"Users": users,
		"Count": len(users),
	}

	if err := t.Execute(&buf, data); err != nil {
		return nil, "", err
	}

	return buf.Bytes(), "text/html", nil
}

func (f *HTMLFormatter) formatFullReport(report *domain.FullReport) ([]byte, string, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Full Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background-color: #f5f5f5; }
        h1, h2 { color: #333; }
        table { border-collapse: collapse; width: 100%; background-color: white; margin-bottom: 20px; box-shadow: 0 2px 4px rgba(0,0,0,0.1); }
        th, td { border: 1px solid #ddd; padding: 12px; text-align: left; }
        th { background-color: #4CAF50; color: white; }
        tr:nth-child(even) { background-color: #f2f2f2; }
        tr:hover { background-color: #e0e0e0; }
        .container { max-width: 1200px; margin: 0 auto; background-color: white; padding: 20px; border-radius: 8px; }
        .stats { display: grid; grid-template-columns: repeat(2, 1fr); gap: 10px; margin-bottom: 20px; }
        .stat-box { background-color: #e3f2fd; padding: 15px; border-radius: 5px; border-left: 4px solid #2196F3; }
        .stat-label { font-weight: bold; color: #555; }
        .stat-value { font-size: 24px; color: #2196F3; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Full Report</h1>
        <p><strong>Generated At:</strong> {{.GeneratedAt}}</p>
        
        <h2>Statistics</h2>
        <div class="stats">
            <div class="stat-box">
                <div class="stat-label">Total Users</div>
                <div class="stat-value">{{.Statistics.TotalUsers}}</div>
            </div>
            <div class="stat-box">
                <div class="stat-label">Total Activities</div>
                <div class="stat-value">{{.Statistics.TotalActivities}}</div>
            </div>
            <div class="stat-box">
                <div class="stat-label">Average Activities</div>
                <div class="stat-value">{{printf "%.2f" .Statistics.AverageActivities}}</div>
            </div>
            <div class="stat-box">
                <div class="stat-label">Users With Activities</div>
                <div class="stat-value">{{.Statistics.UsersWithActivities}}</div>
            </div>
        </div>

        <h2>Users ({{.TotalUsers}})</h2>
        <table>
            <thead>
                <tr>
                    <th>ID</th>
                    <th>Name</th>
                    <th>Email</th>
                </tr>
            </thead>
            <tbody>
                {{range .Users}}
                <tr>
                    <td>{{.ID}}</td>
                    <td>{{.Name}}</td>
                    <td>{{.Email}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>

        <h2>Activities ({{len .Activities}})</h2>
        <table>
            <thead>
                <tr>
                    <th>User ID</th>
                    <th>User Name</th>
                    <th>Activity</th>
                    <th>Processed At</th>
                    <th>Processed By</th>
                </tr>
            </thead>
            <tbody>
                {{range .Activities}}
                <tr>
                    <td>{{.UserID}}</td>
                    <td>{{.UserName}}</td>
                    <td>{{.Activity}}</td>
                    <td>{{.ProcessedAt}}</td>
                    <td>{{.ProcessedBy}}</td>
                </tr>
                {{end}}
            </tbody>
        </table>
    </div>
</body>
</html>
`

	t, err := template.New("fullreport").Parse(tmpl)
	if err != nil {
		return nil, "", err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, report); err != nil {
		return nil, "", err
	}

	return buf.Bytes(), "text/html", nil
}

func (f *HTMLFormatter) formatStatistics(stats *domain.Statistics) ([]byte, string, error) {
	tmpl := `
<!DOCTYPE html>
<html>
<head>
    <title>Statistics Report</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 20px; background-color: #f5f5f5; }
        h1 { color: #333; }
        .container { max-width: 800px; margin: 0 auto; background-color: white; padding: 20px; border-radius: 8px; }
        .stats { display: grid; grid-template-columns: repeat(2, 1fr); gap: 15px; }
        .stat-box { background-color: #e3f2fd; padding: 20px; border-radius: 5px; border-left: 4px solid #2196F3; }
        .stat-label { font-weight: bold; color: #555; margin-bottom: 10px; }
        .stat-value { font-size: 32px; color: #2196F3; font-weight: bold; }
    </style>
</head>
<body>
    <div class="container">
        <h1>Statistics Report</h1>
        <div class="stats">
            <div class="stat-box">
                <div class="stat-label">Total Users</div>
                <div class="stat-value">{{.TotalUsers}}</div>
            </div>
            <div class="stat-box">
                <div class="stat-label">Total Activities</div>
                <div class="stat-value">{{.TotalActivities}}</div>
            </div>
            <div class="stat-box">
                <div class="stat-label">Average Activities Per User</div>
                <div class="stat-value">{{printf "%.2f" .AverageActivities}}</div>
            </div>
            <div class="stat-box">
                <div class="stat-label">Users With Activities</div>
                <div class="stat-value">{{.UsersWithActivities}}</div>
            </div>
        </div>
    </div>
</body>
</html>
`

	t, err := template.New("statistics").Parse(tmpl)
	if err != nil {
		return nil, "", err
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, stats); err != nil {
		return nil, "", err
	}

	return buf.Bytes(), "text/html", nil
}
