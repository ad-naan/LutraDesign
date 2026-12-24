package design

import (
	"fmt"
	"regexp"
	"strings"
)

type PageJob struct {
	FileKey       string `json:"fileKey"`
	Document      string `json:"document"`
	PageID        string `json:"pageId" jsonschema:"Current page id from selection"`
	Action        string `json:"action" jsonschema:"create, switch or rename. Only the current page may be renamed."`
	Name          string `json:"name,omitempty"`
	PreviousName  string `json:"previousName,omitempty"`
	DestinationID string `json:"destinationId,omitempty" jsonschema:"Pass a page id from library only for switch."`
}

func (q PageJob) Validate() error {
	if !ValidKey(q.FileKey) || strings.TrimSpace(q.Document) == "" || !nodePattern.MatchString(q.PageID) {
		return fmt.Errorf("请重新确认文件和页面")
	}
	if q.Action == "switch" && nodePattern.MatchString(q.DestinationID) && q.Name == "" && q.PreviousName == "" {
		return nil
	}
	if strings.TrimSpace(q.Name) != "" && len(q.Name) <= 240 && q.DestinationID == "" && (q.Action == "create" && q.PreviousName == "" || q.Action == "rename" && q.PreviousName != "") {
		return nil
	}
	return fmt.Errorf("请核对要创建或切换的页面，重命名时需提供原页面名称")
}

type ReviewJob struct {
	Source  Source `json:"source"`
	Action  string `json:"action" jsonschema:"list, add, resolve or reopen. These are plugin notes stored with the node. No messages or notifications."`
	ID      string `json:"id,omitempty" jsonschema:"Stable unique request id for add, or note id for resolve and reopen."`
	Message string `json:"message,omitempty"`
}

var noteID = regexp.MustCompile("^[A-Za-z0-9_-]{1,64}$")

func (q ReviewJob) Plan() (map[string]any, error) {
	t, e := ParseTarget(q.Source.URL)
	if e != nil || !nodePattern.MatchString(q.Source.PageID) || q.Source.Name == "" {
		return nil, fmt.Errorf("请核对批注目标")
	}
	if !(q.Action == "list" && q.ID == "" && q.Message == "" || noteID.MatchString(q.ID) && (q.Action == "add" && strings.TrimSpace(q.Message) != "" && len(q.Message) <= 1200 || one(q.Action, "resolve", "reopen") && q.Message == "")) {
		return nil, fmt.Errorf("请检查批注编号、内容或操作")
	}
	return map[string]any{"target": t, "pageId": q.Source.PageID, "name": q.Source.Name, "action": q.Action, "id": q.ID, "message": q.Message}, nil
}

type PrototypeJob struct {
	Source   Source `json:"source" jsonschema:"Selected or session-created top-level frame"`
	Document string `json:"document"`
	NodeID   string `json:"nodeId" jsonschema:"Node within source frame from audit"`
	Revision string `json:"revision"`
	Links    []Link `json:"links" jsonschema:"Append interactions to this node. Set each key to source. Existing reactions are preserved."`
}

func (q PrototypeJob) Plan() (map[string]any, error) {
	t, e := ParseTarget(q.Source.URL)
	if e != nil || !nodePattern.MatchString(q.Source.PageID) || q.Source.Name == "" || q.Document == "" || !nodePattern.MatchString(q.NodeID) || !revisionPattern.MatchString(q.Revision) || len(q.Links) == 0 {
		return nil, fmt.Errorf("请先读取原型图层和版本")
	}
	if err := (Scene{Links: q.Links}).validateExtras(map[string]Layer{"source": {Kind: "FRAME"}}); err != nil {
		return nil, err
	}
	return map[string]any{"target": t, "document": q.Document, "name": q.Source.Name, "pageId": q.Source.PageID, "nodeId": q.NodeID, "revision": q.Revision, "links": q.Links}, nil
}
