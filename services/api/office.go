package main

// Virtual office: every brand (tenant) gets its own AI team office —
// agents with roles, a meeting room with decisions/approvals, and a command
// bar. The owner gives an order; it is distributed as tasks to agents and
// returns results that need human approval. Plan limits apply per tenant.

import (
	"encoding/json"
	"fmt"
	"sort"
	"strings"
	"time"
)

type Agent struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	Role       string `json:"role"`
	Department string `json:"department"`
	Emoji      string `json:"emoji"`
	Status     string `json:"status"` // working | waiting_approval | idle
	Task       string `json:"current_task"`
	Desk       int    `json:"desk"`
}

var agentRoster = []Agent{
	{"manager", "كابتن النمو", "مدير المكتب", "الإدارة", "🧭", "idle", "بيوزع الأوامر ويراجع القرارات", 0},
	{"marketing", "سارة التسويق", "تسويق", "التسويق", "📣", "idle", "خطط وعروض ورسائل بيع", 1},
	{"content", "كريم المحتوى", "محتوى", "المحتوى", "🎬", "idle", "بوستات وفيديوهات قصيرة", 2},
	{"ads", "عمر الإعلانات", "إعلانات", "الإعلانات", "🎯", "idle", "حملات وميزانيات واختبارات", 3},
	{"sales", "منى المبيعات", "مبيعات", "المبيعات", "🤝", "idle", "متابعة عملاء وإغلاق حجوزات", 4},
	{"support", "يوسف الدعم", "دعم", "الدعم", "💬", "idle", "ردود وشكاوى وتقييمات", 5},
	{"analytics", "ليلى التحليل", "تحليل", "التحليل", "📊", "idle", "أرقام وقرارات وأدلة", 6},
	{"finance", "حسام المالية", "مالية", "المالية", "💰", "idle", "هامش وتكلفة وعائد", 7},
}

func planLimits(plan string) (agents int, commands int) {
	switch plan {
	case "pro":
		return 8, 500
	case "growth":
		return 8, 100
	default: // starter
		return 4, 20
	}
}

type OfficeTask struct {
	ID        int64  `json:"id"`
	TenantID  int64  `json:"tenant_id"`
	CommandID int64  `json:"command_id"`
	AgentID   string `json:"agent_id"`
	AgentName string `json:"agent_name"`
	Title     string `json:"title"`
	Result    string `json:"result"`
	Status    string `json:"status"` // pending_approval | approved | rejected
	DueDays   int    `json:"due_days"`
	CreatedAt int64  `json:"created_at"`
}
type OfficeCommand struct {
	ID        int64  `json:"id"`
	TenantID  int64  `json:"tenant_id"`
	Text      string `json:"text"`
	CreatedAt int64  `json:"created_at"`
}

// distributeCommand maps an owner order to agent tasks. Results reference the
// brand's latest decision headline when available — work, not decoration.
func distributeCommand(command, brand, headline string) []OfficeTask {
	c := command
	type job struct {
		agent, title, result string
		due                  int
	}
	var jobs []job
	brandRef := brand
	if brandRef == "" {
		brandRef = "براندك"
	}
	decisionRef := ""
	if headline != "" {
		decisionRef = fmt.Sprintf(" مربوط بقرارك الأول الحالي: «%s».", headline)
	}
	add := func(agent, title, result string, due int) {
		jobs = append(jobs, job{agent, title, result, due})
	}
	switch {
	case containsAny(c, "إعلان", "اعلان", "حملة", "ميزانية", "صرف"):
		add("ads", "جهّز خطة الحملة", fmt.Sprintf("خطة حملة لـ%s: اختبار ٣ أيام بزاويتين (سعر واضح / ثقة وتقييمات)، سقف صرف يومي باعتمادك، وقياس بتكلفة البيع مش الرسالة.%s", brandRef, decisionRef), 1)
		add("analytics", "حدد أرقام الحكم", "هحسب أقصى تكلفة رسالة تكسبك من هامشك ونسبة تحويلك، وأوقف أي إعلان يتعداها.", 1)
		add("finance", "راجع الميزانية", "مراجعة هامش وعائد متوقع كمدى بافتراضاته قبل أي صرف — لا صرف بدون اعتمادك.", 1)
	case containsAny(c, "محتوى", "بوست", "فيديو", "ريلز", "تصميم"):
		add("content", "اكتب محتوى الأسبوع", fmt.Sprintf("٧ أفكار محتوى لـ%s: مشكلة وحل، قبل/بعد، سؤال شائع، عرض، تقييمات، كواليس، دعوة حجز — كلها مسودات لاعتمادك.", brandRef), 2)
		add("marketing", "راجع زاوية البيع", "مراجعة كل قطعة: هل فيها عرض واضح ودعوة إجراء واحدة؟", 2)
	case containsAny(c, "عميل", "عملاء", "واتساب", "رد", "حجز", "مبيعات", "بيع"):
		add("sales", "جهّز متابعة العملاء", fmt.Sprintf("قائمة متابعة لـ%s: اللي سأل وما حجز، والقدام النايمين على دفعات ١٠٠، بصياغة شخصية واعتمادك قبل الإرسال.%s", brandRef, decisionRef), 1)
		add("support", "جهّز الردود", "ردود جاهزة بالعامية للسعر والحجز والمكان والمتابعة، كلها pending لاعتمادك.", 1)
	case containsAny(c, "سعر", "عرض", "خصم", "تسعير"):
		add("finance", "احسب أثر السعر", "حساب أثر أي تغيير سعر على الهامش والمبيعات كمدى بافتراضات صريحة، مقارنة بأسعار منافسينك.", 1)
		add("marketing", "صيغ العرض", "صياغة عرض يبرر السعر بقيمة واضحة بدل خصم ياكل الهامش.", 2)
		add("manager", "قرار التسعير", "تجميع الحساب والصياغة في قرار واحد: اعمل إيه وما تعملش إيه وليه.", 2)
	case containsAny(c, "شكوى", "تقييم", "زعلان", "مشكلة"):
		add("support", "عالج الشكاوى", "رد حل لكل شكوى متكررة + متابعة بعد الحل وطلب تقييم، باعتمادك.", 1)
		add("manager", "صلّح السبب", "تحديد خطوة الشغل اللي بتسبب الشكوى وتعديلها، مش الرد بس.", 3)
	default:
		add("manager", "وزّع الأمر وحضّر قرار", fmt.Sprintf("استلمت أمرك عن %s. هوزعه على الفريق وأرجع لك بخطة ومهام قابلة للاعتماد.%s", brandRef, decisionRef), 1)
		add("analytics", "اجمع الأدلة", "مراجعة أرقام البراند والقرارات الحالية قبل التنفيذ.", 1)
		add("marketing", "جهّز التنفيذ التسويقي", "تحويل الأمر لعرض ورسالة وقناة، مسودة لاعتمادك.", 2)
	}
	nameOf := map[string]string{}
	for _, a := range agentRoster {
		nameOf[a.ID] = a.Name
	}
	out := make([]OfficeTask, 0, len(jobs))
	for _, j := range jobs {
		out = append(out, OfficeTask{
			AgentID: j.agent, AgentName: nameOf[j.agent], Title: j.title,
			Result: j.result, Status: "pending_approval", DueDays: j.due,
			CreatedAt: time.Now().Unix(),
		})
	}
	return out
}

func containsAny(s string, keys ...string) bool {
	for _, k := range keys {
		if strings.Contains(s, k) {
			return true
		}
	}
	return false
}

// officeState builds the tenant's office view from live tenant data.
func (s *server) officeState(tenantID int64, plan string) map[string]any {
	agentLimit, commandLimit := planLimits(plan)
	pendingTasks, pendingDecisions, pendingReplies, newInbox, draftContent := 0, 0, 0, 0, 0
	commandsUsed := 0
	latestHeadline := ""
	var latestID int64
	busy := map[string]string{}
	for _, t := range s.st.officeTasks {
		if t.TenantID != tenantID {
			continue
		}
		if t.Status == "pending_approval" {
			pendingTasks++
			busy[t.AgentID] = t.Title
		}
	}
	for _, c := range s.st.officeCommands {
		if c.TenantID == tenantID {
			commandsUsed++
		}
	}
	for _, d := range s.st.decisions {
		if d.TenantID == tenantID {
			if d.Status == "pending_approval" {
				pendingDecisions++
			}
			if d.ID > latestID {
				latestID = d.ID
				var rep DecisionReport
				if json.Unmarshal(d.Report, &rep) == nil {
					latestHeadline = rep.Headline
				}
			}
		}
	}
	for _, r := range s.st.replies {
		if r.TenantID == tenantID && r.Status == "pending_approval" {
			pendingReplies++
		}
	}
	for _, c := range s.st.conversations {
		if c.TenantID == tenantID && c.Status == "new" {
			newInbox++
		}
	}
	for _, c := range s.st.content {
		if c.TenantID == tenantID && c.Status == "draft" {
			draftContent++
		}
	}
	agents := make([]Agent, 0, agentLimit)
	for i, a := range agentRoster {
		if i >= agentLimit {
			break
		}
		if task, ok := busy[a.ID]; ok {
			a.Status = "waiting_approval"
			a.Task = task + " — مستنية اعتمادك"
		} else if a.ID == "support" && (pendingReplies > 0 || newInbox > 0) {
			a.Status = "working"
			a.Task = fmt.Sprintf("%d رد مستني اعتماد و%d رسالة جديدة", pendingReplies, newInbox)
		} else if a.ID == "content" && draftContent > 0 {
			a.Status = "working"
			a.Task = fmt.Sprintf("%d قطعة محتوى مسودة", draftContent)
		} else if a.ID == "manager" && pendingDecisions > 0 {
			a.Status = "waiting_approval"
			a.Task = fmt.Sprintf("%d قرار مستني اعتمادك في غرفة الاجتماعات", pendingDecisions)
		}
		agents = append(agents, a)
	}
	tasks := []*OfficeTask{}
	for _, t := range s.st.officeTasks {
		if t.TenantID == tenantID {
			tasks = append(tasks, t)
		}
	}
	sort.Slice(tasks, func(i, j int) bool { return tasks[i].ID > tasks[j].ID })
	return map[string]any{
		"agents": agents,
		"meeting_room": map[string]any{
			"pending_decisions": pendingDecisions,
			"pending_tasks":     pendingTasks,
			"pending_replies":   pendingReplies,
			"latest_headline":   latestHeadline,
		},
		"tasks": tasks,
		"usage": map[string]any{
			"plan": plan, "agents_limit": agentLimit,
			"commands_used": commandsUsed, "commands_limit": commandLimit,
		},
	}
}
