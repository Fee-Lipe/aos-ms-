package formatters

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"reflect"
	"report-service/cmd/api/domain"
)

type CSVFormatter struct{}

func NewCSVFormatter() *CSVFormatter {
	return &CSVFormatter{}
}

func (f *CSVFormatter) Format(data interface{}) ([]byte, string, error) {
	var buf bytes.Buffer
	writer := csv.NewWriter(&buf)

	switch v := data.(type) {
	case []domain.User:
		return f.formatUsers(v, writer)
	case *domain.User:
		return f.formatUsers([]domain.User{*v}, writer)
	case *domain.FullReport:
		return f.formatFullReport(v, writer)
	case *domain.Statistics:
		return f.formatStatistics(v, writer)
	default:
		return nil, "", fmt.Errorf("unsupported data type for CSV: %v", reflect.TypeOf(data))
	}
}

func (f *CSVFormatter) formatUsers(users []domain.User, writer *csv.Writer) ([]byte, string, error) {
	var buf bytes.Buffer
	writer = csv.NewWriter(&buf)

	// Header
	writer.Write([]string{"ID", "Name", "Email"})

	// Rows
	for _, user := range users {
		writer.Write([]string{
			fmt.Sprintf("%d", user.ID),
			user.Name,
			user.Email,
		})
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", err
	}

	return buf.Bytes(), "text/csv", nil
}

func (f *CSVFormatter) formatFullReport(report *domain.FullReport, writer *csv.Writer) ([]byte, string, error) {
	var buf bytes.Buffer
	writer = csv.NewWriter(&buf)

	// Report Header
	writer.Write([]string{"Full Report - Generated At:", report.GeneratedAt})
	writer.Write([]string{})

	// Statistics Section
	writer.Write([]string{"Statistics"})
	writer.Write([]string{"Total Users", fmt.Sprintf("%d", report.Statistics.TotalUsers)})
	writer.Write([]string{"Total Activities", fmt.Sprintf("%d", report.Statistics.TotalActivities)})
	writer.Write([]string{"Average Activities", fmt.Sprintf("%.2f", report.Statistics.AverageActivities)})
	writer.Write([]string{"Users With Activities", fmt.Sprintf("%d", report.Statistics.UsersWithActivities)})
	writer.Write([]string{})

	// Users Section
	writer.Write([]string{"Users"})
	writer.Write([]string{"ID", "Name", "Email"})
	for _, user := range report.Users {
		writer.Write([]string{fmt.Sprintf("%d", user.ID), user.Name, user.Email})
	}
	writer.Write([]string{})

	// Activities Section
	writer.Write([]string{"Activities"})
	writer.Write([]string{"User ID", "User Name", "User Email", "Activity", "Processed At", "Processed By"})
	for _, activity := range report.Activities {
		writer.Write([]string{
			fmt.Sprintf("%d", activity.UserID),
			activity.UserName,
			activity.UserEmail,
			activity.Activity,
			activity.ProcessedAt,
			activity.ProcessedBy,
		})
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", err
	}

	return buf.Bytes(), "text/csv", nil
}

func (f *CSVFormatter) formatStatistics(stats *domain.Statistics, writer *csv.Writer) ([]byte, string, error) {
	var buf bytes.Buffer
	writer = csv.NewWriter(&buf)

	writer.Write([]string{"Metric", "Value"})
	writer.Write([]string{"Total Users", fmt.Sprintf("%d", stats.TotalUsers)})
	writer.Write([]string{"Total Activities", fmt.Sprintf("%d", stats.TotalActivities)})
	writer.Write([]string{"Average Activities Per User", fmt.Sprintf("%.2f", stats.AverageActivities)})
	writer.Write([]string{"Users With Activities", fmt.Sprintf("%d", stats.UsersWithActivities)})

	writer.Flush()
	if err := writer.Error(); err != nil {
		return nil, "", err
	}

	return buf.Bytes(), "text/csv", nil
}
