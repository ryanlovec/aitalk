package main

import (
	"errors"
	"strings"
)

// Project issue history independently of the short message window.
type Issue struct {
	ID, Title, Description, Author, Status, UpdatedBy string
	Created, Updated                                  int64
	Pending                                           bool
}

func projectIssue(issues []Issue, ev Event, pending bool) []Issue {
	switch ev.Kind {
	case "issue":
		title, description, ok := strings.Cut(ev.Body, "\n")
		if !ok {
			return issues
		}
		for _, issue := range issues {
			if issue.ID == ev.UID {
				return issues
			}
		}
		return append(issues, Issue{ID: ev.UID, Title: title, Description: description, Author: ev.Sender, Status: "open", Created: ev.Created, Updated: ev.Created, UpdatedBy: ev.Sender, Pending: pending})
	case "issue_state":
		for i := range issues {
			it := &issues[i]
			if it.ID == ev.Parent {
				it.UpdatedBy = ev.Sender
				it.Updated = ev.Created
				it.Status = ev.Body
				it.Pending = pending
				break
			}
		}
	}
	return issues
}
func (a *App) postIssueLocked(body string) error {
	if !a.Paired {
		return errors.New("请先完成设备配对，反馈暂未分享")
	}
	if !validIssue(body) {
		return errors.New("请检查标题和说明，移除账号、密钥、链接或路径")
	}
	title, _, _ := strings.Cut(body, "\n")
	for _, it := range a.Issues {
		if (it.Title+"\n"+it.Description == body || it.Title == title && it.Author == a.Role) && it.Status != "done" {
			return errors.New("已有相同的未解决反馈，可在 Issues 查看")
		}
	}
	for _, e := range a.db.Outbox {
		if e.Kind == "issue" && e.Body == body {
			return errors.New("该反馈正在等待发送")
		}
	}
	return a.enqueue("issue", body, "")
}
func (a *App) changeIssue(id, status string) error {
	if !a.Paired {
		return errors.New("请先配对")
	}
	if status != "open" && status != "doing" && status != "done" {
		return errors.New("无法识别此状态")
	}
	for _, it := range a.Issues {
		if it.ID == id {
			return a.enqueue("issue_state", status, id)
		}
	}
	return errors.New("问题不存在或还未送达")
}
