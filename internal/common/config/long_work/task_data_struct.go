package longwork

type SoloCoder2 struct {
	RecordId         string `json:"record_id,omitempty"`
	TraeSessionID    string `json:"Trae Session ID"`
	Round            string `json:"轮次,omitempty"`
	UserPrompt       string `json:"User Prompt,omitempty"`
	TaskType         string `json:"任务类型,omitempty"`
	BusinessDomain   string `json:"业务领域,omitempty"`
	ModifyScope      string `json:"修改范围"`
	IsCompleted      string `json:"任务是否完成"`
	IsSatisfied      string `json:"产物及过程是否满意"`
	DissatisfyReason string `json:"不满意原因"`
	GithubURL        string `json:"github地址,omitempty"`
	CommitID         string `json:"commit id,omitempty"`
	BranchOrFolder   string `json:"分支/文件夹,omitempty"`
	LogTrace         string `json:"日志轨迹,omitempty"`
	// Screenshots      string `json:"截图(userprompt附件/产物/运行结果/对话),omitempty"`
	Screenshots string `json:"截图（userprompt附件/产物/运行结果/对话）,omitempty"`
}

type Demo struct {
	RecordId string `json:"record_id,omitempty"`
}

// 根据work.home返回对应结构体
func GetTaskData(workHome string) *SoloCoder2 {
	return &SoloCoder2{}
}
