package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"sort"
	"strings"
	"time"

	jira "github.com/andygrunwald/go-jira/v2/cloud"
)

type TransitionCheckResponse struct {
	TicketRequested []string               `json:"ticketRequested"`
	Tasks           []JiraTransitionResult `json:"tasks"`
}

type JiraTransitionResult struct {
	Key         string       `json:"key"`
	Status      string       `json:"status"`
	Description string       `json:"description"`
	Type        string       `json:"type"`
	Project     string       `json:"project"`
	Created     string       `json:"created"`
	Updated     string       `json:"updated"`
	Assignee    *string      `json:"assignee"`
	Reporter    string       `json:"reporter"`
	Priority    string       `json:"priority"`
	Transitions []Transition `json:"transitions"`
}

type Transition struct {
	FromStatus     string `json:"from_status"`
	ToStatus       string `json:"to_status"`
	Author         string `json:"author"`
	AuthorEmail    string `json:"author_user_name"`
	TransitionTime string `json:"transition_time"`
}

type JiraClient struct {
	client *jira.Client
}

func NewJiraClient() (*JiraClient, error) {
	jiraToken := os.Getenv("JIRA_API_TOKEN")
	if jiraToken == "" {
		return nil, fmt.Errorf("JIRA_API_TOKEN not set")
	}
	jiraURL := os.Getenv("JIRA_URL")
	if jiraURL == "" {
		return nil, fmt.Errorf("JIRA_URL not set")
	}
	jiraUsername := os.Getenv("JIRA_USERNAME")
	if jiraUsername == "" {
		return nil, fmt.Errorf("JIRA_USERNAME not set")
	}

	tp := jira.BasicAuthTransport{
		Username: jiraUsername,
		APIToken: jiraToken,
	}
	client, err := jira.NewClient(jiraURL, tp.Client())
	if err != nil {
		return nil, fmt.Errorf("jira.NewClient error: %v", err)
	}

	return &JiraClient{client: client}, nil
}

func (jc *JiraClient) FetchJiraDetails(jiraIDs []string) TransitionCheckResponse {
	resp := TransitionCheckResponse{TicketRequested: jiraIDs}

	for _, jiraID := range jiraIDs {
		issue, _, err := jc.client.Issue.Get(context.Background(), jiraID, &jira.GetQueryOptions{Expand: "changelog"})
		if issue == nil {
			fmt.Fprintf(os.Stderr, "Error fetching %s: %v\n", jiraID, err)
			resp.Tasks = append(resp.Tasks, JiraTransitionResult{
				Key:         jiraID,
				Status:      "Error",
				Description: "Error: Could not retrieve issue",
				Type:        "Error",
				Transitions: []Transition{},
			})
			continue
		}

		result := JiraTransitionResult{
			Key:         issue.Key,
			Status:      issue.Fields.Status.Name,
			Description: getDescription(issue.Fields.Description),
			Type:        issue.Fields.Type.Name,
			Project:     issue.Fields.Project.Key,
			Created:     getTimeAsString(issue.Fields.Created),
			Updated:     getTimeAsString(issue.Fields.Updated),
			Assignee:    getAssignee(issue.Fields.Assignee),
			Reporter:    issue.Fields.Reporter.DisplayName,
			Priority:    issue.Fields.Priority.Name,
			Transitions: []Transition{},
		}

		if len(issue.Changelog.Histories) > 0 {
			for _, history := range issue.Changelog.Histories {
				for _, item := range history.Items {
					if item.Field == "status" {
						result.Transitions = append(result.Transitions, Transition{
							FromStatus:     item.FromString,
							ToStatus:       item.ToString,
							Author:         history.Author.DisplayName,
							AuthorEmail:    history.Author.EmailAddress,
							TransitionTime: history.Created,
						})
					}
				}
			}
		}
		resp.Tasks = append(resp.Tasks, result)
	}

	return resp
}

func getDescription(desc interface{}) string {
	if desc == nil {
		return ""
	}

	if descMap, ok := desc.(map[string]interface{}); ok {
		if content, exists := descMap["content"]; exists {
			if contentArray, ok := content.([]interface{}); ok {
				var result strings.Builder
				for _, item := range contentArray {
					if itemMap, ok := item.(map[string]interface{}); ok {
						if itemType, exists := itemMap["type"]; exists && itemType == "paragraph" {
							if itemContent, exists := itemMap["content"]; exists {
								if arr, ok := itemContent.([]interface{}); ok {
									for _, textItem := range arr {
										if textMap, ok := textItem.(map[string]interface{}); ok {
											if textType, exists := textMap["type"]; exists && textType == "text" {
												if text, exists := textMap["text"]; exists {
													if textStr, ok := text.(string); ok {
														result.WriteString(textStr)
													}
												}
											}
										}
									}
								}
							}
						}
					}
				}
				return result.String()
			}
		}
	}

	return fmt.Sprintf("%v", desc)
}

func getAssignee(assignee *jira.User) *string {
	if assignee == nil {
		return nil
	}
	return &assignee.DisplayName
}

func getTimeAsString(timeField interface{}) string {
	if timeField == nil {
		return ""
	}

	jsonBytes, err := json.Marshal(timeField)
	if err == nil {
		var timeStr string
		if json.Unmarshal(jsonBytes, &timeStr) == nil {
			return timeStr
		}
	}

	val := reflect.ValueOf(timeField)
	if val.Kind() == reflect.String {
		return val.String()
	}

	if val.Kind() == reflect.Struct {
		tf := val.FieldByName("Time")
		if tf.IsValid() && tf.CanInterface() {
			if t, ok := tf.Interface().(time.Time); ok {
				return t.Format("2006-01-02T15:04:05.000-0700")
			}
		}
	}

	return fmt.Sprintf("%v", timeField)
}

func formatWorkflow(transitions []Transition) string {
	if len(transitions) == 0 {
		return "No transitions available"
	}

	sorted := make([]Transition, len(transitions))
	copy(sorted, transitions)
	sort.Slice(sorted, func(i, j int) bool {
		return sorted[i].TransitionTime > sorted[j].TransitionTime
	})

	statuses := make(map[string]bool)
	var statusList []string

	for i := len(sorted) - 1; i >= 0; i-- {
		t := sorted[i]
		if t.FromStatus != "" && !statuses[t.FromStatus] {
			statuses[t.FromStatus] = true
			statusList = append(statusList, t.FromStatus)
		}
		if t.ToStatus != "" && !statuses[t.ToStatus] {
			statuses[t.ToStatus] = true
			statusList = append(statusList, t.ToStatus)
		}
	}

	if len(statusList) == 0 {
		return "No workflow data"
	}

	return strings.Join(statusList, " → ")
}

func escapeMarkdown(text string) string {
	return strings.ReplaceAll(text, "|", "\\|")
}

func generateMarkdownContent(data TransitionCheckResponse) string {
	content := "# Jira Tickets Summary\n"
	content += fmt.Sprintf("Found %d associated tickets.\n\n", len(data.Tasks))

	content += "| Key | Summary | Type | Priority | Workflow |\n"
	content += "|-----|---------|------|----------|----------|\n"

	for _, task := range data.Tasks {
		key := escapeMarkdown(task.Key)
		desc := escapeMarkdown(task.Description)
		taskType := escapeMarkdown(task.Type)
		priority := escapeMarkdown(task.Priority)
		workflow := escapeMarkdown(formatWorkflow(task.Transitions))

		if taskType == "Error" {
			if desc == "" {
				desc = "Error retrieving ticket data"
			}
			priority = "N/A"
			workflow = "N/A"
		}

		content += fmt.Sprintf("| %s | %s | %s | %s | %s |\n", key, desc, taskType, priority, workflow)
	}

	return content
}

func GenerateMarkdownReport(data TransitionCheckResponse, outputFile string) error {
	fmt.Println("Step 4: Generating markdown report...")

	content := generateMarkdownContent(data)

	markdownFile := "transformed_jira_data.md"
	if outputFile != "transformed_jira_data.json" {
		baseName := strings.TrimSuffix(outputFile, filepath.Ext(outputFile))
		markdownFile = baseName + ".md"
	}

	if err := writeToFile(markdownFile, []byte(content)); err != nil {
		return fmt.Errorf("error writing markdown file: %v", err)
	}

	fmt.Printf("Markdown report saved to: %s\n", markdownFile)
	return nil
}
