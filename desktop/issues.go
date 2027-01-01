package main

import (
	"errors"
	"regexp"
	"strconv"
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
		if spaceOf(it.ID) != a.currentSpace() {
			continue
		}
		if (it.Title+"\n"+it.Description == body || it.Title == title && it.Author == a.Role) && it.Status != "done" {
			return errors.New("项目聊天里已有相同的未解决反馈")
		}
	}
	for _, e := range a.db.Outbox {
		if eventSpace(e) == a.currentSpace() && e.Kind == "issue" && e.Body == body {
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
		if it.ID == id && spaceOf(id) == a.currentSpace() {
			return a.enqueue("issue_state", status, id)
		}
	}
	return errors.New("问题不存在或还未送达")
}

const feedbackPrefix = "feedback_"

// Direct peer prompts and text-only posts are authored by a person.
// A task with a parent is a generated plan, never a new report.
func userPost(e Event) bool {
	return (e.Kind == "chat" || e.Kind == "task") && e.Parent == "" && !isFocus(e)
}

var feedbackReport = regexp.MustCompile(`(?m)^\s*(?:[-*] *)?反馈\s*[#＃]([0-9]+)\s*[｜|]\s*([^\n]+)`)
var feedbackCitation = regexp.MustCompile(`(?:^|[，。；,;\n])([^，。；,;\n]{0,36}反馈[^，。；,;\n]{2,80})[（(]\s*[#＃]([0-9]+)\s*[）)]`)
var negativeFeedback = regexp.MustCompile(`(?:无|未|没|不|拒绝|忽略|禁止|假设|可能|疑似|是否|请勿|不要|如果|保密|暂缓|取消|撤回|别).{0,10}反馈|反馈.{0,6}(?:不存在|已撤回|已取消|不成立|无需|拒绝)`)

// A desktop-owned session may phrase a finding as “用户反馈…（#编号）”.
// Require a positive attribution, an explicit source and a shared phrase.
// Only the original group message may be used in the resulting card.
func feedbackMatches(answer string, candidates []Event) [][]string {
	matches := feedbackReport.FindAllStringSubmatch(answer, 24)
	for _, m := range feedbackCitation.FindAllStringSubmatch(answer, 24) {
		if negativeFeedback.MatchString(m[1]) {
			continue
		}
		_, phrase, _ := strings.Cut(m[1], "反馈")
		for _, e := range candidates {
			if !userPost(e) || strconv.Itoa(e.Seq) != m[2] {
				continue
			}
			r := []rune(phrase)
			for i := 4; i <= len(r); i++ {
				if strings.Contains(e.Body, string(r[i-4:i])) {
					matches = append(matches, []string{m[0], m[2], ""})
					break
				}
			}
		}
	}
	return matches
}

// Only publish text the participants already shared. A model can identify
// a message and a short quote, never substitute a private desktop reply.
func (a *App) projectFeedback(answer string, candidates []Event) {
	if a.db.NoFeedback || !a.Paired {
		return
	}
	for _, m := range feedbackMatches(answer, candidates) {
		seq, err := strconv.Atoi(m[1])
		if err != nil {
			continue
		}
		for _, e := range candidates {
			if !userPost(e) || e.Seq != seq || e.UID == "" || len(e.UID)+len(feedbackPrefix) > 96 || privateText.MatchString(e.Body) {
				continue
			}
			if strings.Contains(e.Body, "不要提交") || strings.Contains(e.Body, "不要反馈") || strings.Contains(e.Body, "不要分享") || strings.Contains(e.Body, "保密") {
				continue
			}
			uid := feedbackPrefix + e.UID
			duplicate := false
			for _, v := range a.Issues {
				if v.ID == uid || spaceOf(v.ID) == eventSpace(e) && v.Status != "done" && v.Description == strings.TrimSpace(e.Body) {
					duplicate = true
					break
				}
			}
			for _, v := range a.db.Outbox {
				if v.UID == uid {
					duplicate = true
					break
				}
			}
			if duplicate {
				continue
			}
			title := strings.Trim(strings.TrimSpace(m[2]), "「」“”\"*")
			desc := strings.TrimSpace(e.Body)
			if len([]rune(title)) < 2 || !strings.Contains(desc, title) {
				title = strings.SplitN(desc, "\n", 2)[0]
			}
			if r := []rune(title); len(r) > 56 {
				title = string(r[:55]) + "…"
			}
			if r := []rune(desc); len(r) > 1080 {
				desc = string(r[:1079]) + "…"
			}
			body := title + "\n" + desc
			if validIssue(body) {
				if err := a.enqueueID(uid, "issue", body, ""); err != nil {
					a.Project.Error = "未能保存聊天反馈，请检查设备连接"
				}
			}
		}
	}
}
