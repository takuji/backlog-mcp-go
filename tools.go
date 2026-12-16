package backlogmcp

import (
	"context"
	"encoding/json"
	"fmt"
	b "github.com/takuji/backlog-api-client-go"
	"io"
	"net/url"
	"os"
	"strconv"
	"strings"
)

func call(ctx context.Context, c *b.Client, name string, a map[string]any) ([]byte, error) {
	part := func(k string) string { return url.PathEscape(fmt.Sprint(a[k])) }
	project := "projects/" + part("project_key")
	repo := project + "/git/repositories"
	prs := repo + "/" + part("repository_name") + "/pullRequests"
	issue := "issues/" + part("issue_key")
	wiki := "wikis/" + part("wiki_id")
	doc := "documents/" + part("document_id")
	paths := map[string]string{
		"get_space": "space", "get_myself": "users/myself", "list_users": "users", "list_projects": "projects", "get_project": project,
		"search_issues": "issues", "get_issue": issue, "list_comments": issue + "/comments", "create_issue": "issues", "update_issue": issue, "add_comment": issue + "/comments",
		"list_notifications": "notifications", "count_unread_notifications": "notifications/count",
		"list_repositories": repo, "search_pull_requests": prs, "count_pull_requests": prs + "/count", "get_pull_request": prs + "/" + part("number"), "list_pull_request_comments": prs + "/" + part("number") + "/comments",
		"search_wikis": "wikis", "count_wikis": "wikis/count", "get_wiki": wiki, "create_wiki": "wikis", "update_wiki": wiki,
		"search_documents": "documents", "count_documents": "documents/count", "document_tree": "documents/tree", "get_document": doc, "create_document": "documents", "list_document_comments": doc + "/comments",
		"download_issue_attachment": issue + "/attachments/", "download_wiki_attachment": wiki + "/attachments/", "download_document_attachment": doc + "/attachments/",
	}
	path := paths[name]
	method := "GET"
	if strings.HasPrefix(name, "create_") || name == "add_comment" {
		method = "POST"
	}
	if strings.HasPrefix(name, "update_") {
		method = "PATCH"
	}
	p := b.Params{}
	for k, v := range a {
		switch k {
		case "project_key", "repository_name", "issue_key", "wiki_id", "number", "document_id", "attachment_id", "sender_id", "unread_only":
			continue
		}
		if name == "list_users" {
			continue
		}
		parts := strings.Split(k, "_")
		key := parts[0]
		for _, x := range parts[1:] {
			key += strings.ToUpper(x[:1]) + x[1:]
		}
		if list, ok := v.([]any); ok {
			key = strings.TrimSuffix(key, "s")
			ids := []int64{}
			for _, id := range list {
				ids = append(ids, int64(id.(float64)))
			}
			v = ids
		}
		if n, ok := v.(float64); ok {
			v = int64(n)
		}
		p[key] = v
	}
	switch name {
	case "search_issues", "search_documents", "create_wiki", "create_issue", "create_document":
		if key, ok := a["project_key"]; ok {
			pr, err := c.GetProject(ctx, key)
			if err != nil {
				return nil, err
			}
			if method == "POST" {
				p["projectId"] = pr.ID
			} else {
				p["projectId"] = []int64{pr.ID}
			}
		}
		if name == "create_issue" && p["priorityId"] == nil {
			p["priorityId"] = 3
		}
	case "search_wikis", "count_wikis", "count_documents", "document_tree":
		p["projectIdOrKey"] = a["project_key"]
	case "count_unread_notifications":
		p["alreadyRead"] = false
	case "list_watchings", "count_watchings":
		me, err := c.GetMyself(ctx)
		if err != nil {
			return nil, err
		}
		path = fmt.Sprintf("users/%d/watchings", me.ID)
		if name == "count_watchings" {
			path += "/count"
		}
		if a["unread_only"] == true {
			p["resourceAlreadyRead"] = false
		}
	case "list_comments", "list_pull_request_comments":
		p["order"] = "desc"
	}
	switch name {
	case "list_notifications", "list_watchings", "search_issues", "search_documents", "list_comments", "list_pull_request_comments", "search_pull_requests":
		n, ok := p["count"].(int64)
		if !ok {
			n = 20
		}
		p["count"] = min(100, max(1, n))
	}
	download := strings.HasPrefix(name, "download_")
	if download {
		if _, err := strconv.ParseUint(part("attachment_id"), 10, 64); err != nil {
			return nil, err
		}
		path += part("attachment_id")
	}
	if path == "" {
		return nil, fmt.Errorf("unknown tool")
	}
	resp, err := c.Do(ctx, method, path, p)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, 32<<20+1))
	if err != nil || len(data) > 32<<20 {
		return nil, fmt.Errorf("invalid response")
	}
	if download {
		f, err := os.CreateTemp("", "backlog-attachment-*")
		if err != nil {
			return nil, err
		}
		_, err = f.Write(data)
		closeErr := f.Close()
		if err != nil {
			return nil, err
		}
		if closeErr != nil {
			return nil, closeErr
		}
		out := map[string]any{"path": f.Name(), "size": len(data)}
		if strings.HasPrefix(resp.Header.Get("Content-Type"), "text/") && len(data) < 65536 {
			out["content"] = string(data)
		}
		return json.Marshal(out)
	}
	if name == "get_project" {
		var out = map[string]json.RawMessage{"project": data}
		for k, suffix := range map[string]string{"issue_types": "issueTypes", "statuses": "statuses", "categories": "categories", "versions": "versions", "priorities": "priorities"} {
			sub := project + "/" + suffix
			if k == "priorities" {
				sub = k
			}
			res, err := c.Do(ctx, "GET", sub, nil)
			if err != nil {
				return nil, err
			}
			d, err := io.ReadAll(res.Body)
			res.Body.Close()
			if err != nil {
				return nil, err
			}
			out[k] = d
		}
		return json.Marshal(out)
	}
	if name == "list_users" || name == "list_notifications" {
		var rows []map[string]any
		if err := json.Unmarshal(data, &rows); err != nil {
			return nil, err
		}
		filtered := rows[:0]
		for _, row := range rows {
			if q, ok := a["keyword"].(string); ok && !strings.Contains(strings.ToLower(fmt.Sprint(row["name"], row["userId"])), strings.ToLower(q)) {
				continue
			}
			if id := a["sender_id"]; id != nil {
				sender, _ := row["sender"].(map[string]any)
				if sender["id"] != id {
					continue
				}
			}
			filtered = append(filtered, row)
		}
		if name == "list_notifications" {
			return json.Marshal(map[string]any{"notifications": filtered})
		}
		return json.Marshal(filtered)
	}
	return data, nil
}
