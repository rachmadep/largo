package seeders

import (
	"context"
	"strconv"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/hash"
	"go.laravel.com/model"
	"go.laravel.com/storage"

	"app/database/factories"
	"app/models"
)

var All = []laravel.Seeder{
	{Name: "database", Run: database, WithoutEvents: true},
}

type seedProjectSpec struct {
	Name        string
	Description string
	Color       string
}

type seedAttachmentSpec struct {
	TaskIndex int
	Name      string
	Path      string
	MimeType  string
	Contents  string
}

func database(ctx context.Context) error {
	demoUser, err := ensureUser(ctx, "Demo User", "demo@example.com", "password")
	if err != nil {
		return err
	}
	if err := seedDemoWorkspace(ctx, demoUser); err != nil {
		return err
	}

	nadiaUser, err := ensureUser(ctx, "Nadia Pratama", "nadia@example.com", "password")
	if err != nil {
		return err
	}
	if err := seedNadiaWorkspace(ctx, nadiaUser); err != nil {
		return err
	}

	return seedSharedCollaboration(ctx, demoUser, nadiaUser)
}

func ensureUser(ctx context.Context, name, email, password string) (models.User, error) {
	user, err := model.Query[models.User]().WhereEq("email", email).First(ctx)
	if err == nil {
		return user, nil
	}
	if !db.IsNotFound(err) {
		return models.User{}, err
	}

	hashed, hashErr := hash.Make(ctx, password)
	if hashErr != nil {
		return models.User{}, hashErr
	}

	return factories.User.Create(ctx, func(u *models.User) {
		u.Name = name
		u.Email = email
		u.Password = &hashed
	})
}

func ensureProjects(ctx context.Context, userID int64, specs []seedProjectSpec) (map[string]int64, error) {
	existing, err := model.Query[models.Project]().WhereEq("user_id", userID).Get(ctx)
	if err != nil {
		return nil, err
	}

	byName := make(map[string]int64, len(existing)+len(specs))
	for _, p := range existing {
		byName[p.Name] = p.ID
	}

	for _, spec := range specs {
		if _, ok := byName[spec.Name]; ok {
			continue
		}
		desc := spec.Description
		project := models.Project{
			UserID:      userID,
			Name:        spec.Name,
			Description: &desc,
			Color:       spec.Color,
		}
		if err := model.Create(ctx, &project); err != nil {
			return nil, err
		}
		byName[project.Name] = project.ID
	}

	return byName, nil
}

func seedDemoWorkspace(ctx context.Context, user models.User) error {
	projectIDs, err := ensureProjects(ctx, user.ID, []seedProjectSpec{
		{
			Name:        "Largo Core API",
			Description: "PostgreSQL migrations, session auth, ownership policies, and resource handlers.",
			Color:       "indigo",
		},
		{
			Name:        "Design System & UI",
			Description: "Largo brand tokens, Svelte 5 components, dark/light mode, and Kanban polish.",
			Color:       "violet",
		},
		{
			Name:        "Real-Time Sync",
			Description: "Reverb WebSockets on port 8085, private channel auth, and Inertia Live props.",
			Color:       "sky",
		},
		{
			Name:        "Mobile & Responsive",
			Description: "Split auth layout, collapsible sidebar rail, touch targets, and mobile drawers.",
			Color:       "rose",
		},
		{
			Name:        "DevOps & Launch",
			Description: "Feature test suite, Docker Compose PostgreSQL 16, and single binary builds.",
			Color:       "emerald",
		},
		{
			Name:        "Customer Onboarding",
			Description: "Seeded workspace tour, documentation, and quick-start developer guides.",
			Color:       "amber",
		},
	})
	if err != nil {
		return err
	}

	existingTasks, err := model.Query[models.Task]().WhereEq("user_id", user.ID).Count(ctx)
	if err != nil {
		return err
	}
	if existingTasks > 0 {
		return nil
	}

	today := time.Now()
	dayOffset := func(days int) *string {
		s := today.AddDate(0, 0, days).Format("2006-01-02")
		return &s
	}
	text := func(s string) *string { return &s }
	projRef := func(name string) *int64 {
		id := projectIDs[name]
		return &id
	}

	// 24 tasks across todo (9), in_progress (7), and done (8), including 2 uncategorized tasks.
	samples := []models.Task{
		// --- DONE (8 tasks) ---
		{
			UserID:      user.ID,
			ProjectID:   projRef("Largo Core API"),
			Title:       "Set up PostgreSQL & forward-only migrations",
			Description: text("Verify Docker Compose database port 5434, run schema migrations, and confirm RefreshDatabase isolation."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-6),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Largo Core API"),
			Title:       "Configure session authentication & login rate limiting",
			Description: text("Protect workspace routes with auth.Authenticate and throttle login attempts with auth.AttemptThrottled."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-5),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Real-Time Sync"),
			Title:       "Authorize private Reverb workspace channels",
			Description: text("Validate user identity in routes/channels.go so only workspace owners receive WorkspaceUpdated events."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-4),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Design System & UI"),
			Title:       "Create Largo SVG logo mark, favicon, and banner",
			Description: text("Design geometric L squircle mark in Deep Indigo with sky-cyan Kanban momentum bars."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(-3),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Design System & UI"),
			Title:       "Implement zero-FOUC dark & light mode switching",
			Description: text("Sync <meta name=\"color-scheme\">, CSS light-dark() tokens, and Settings Appearance selector."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-2),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Mobile & Responsive"),
			Title:       "Launch 2-side split Login & Register layout",
			Description: text("Add obsidian-indigo showcase panel with Kanban preview alongside accessible autofill form."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(-1),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Mobile & Responsive"),
			Title:       "Build collapsible desktop sidebar & ⌘B shortcut",
			Description: text("Support expanded 256px sidebar and 72px icon rail with persisted preference in localStorage."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(-1),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("DevOps & Launch"),
			Title:       "Write feature test coverage for task details & uploads",
			Description: text("Verify subtasks, comments, private attachment downloads, and storage cleanup on deletion."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(-2),
		},

		// --- IN PROGRESS (7 tasks) ---
		{
			UserID:      user.ID,
			ProjectID:   projRef("Largo Core API"),
			Title:       "Audit task & attachment ownership policies",
			Description: text("Ensure every nested subtask, comment, and private disk download validates user ownership."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(0),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Design System & UI"),
			Title:       "Refine Kanban drag-and-drop card micro-interactions",
			Description: text("Fine-tune optimistic column moves, drop-zone highlights, and priority badge contrast."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(1),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Real-Time Sync"),
			Title:       "Optimize Inertia Live prop throttling on rapid updates",
			Description: text("Verify 300ms throttle window prevents redundant reloads during bulk subtask toggling."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(-1), // Overdue active task to highlight due-date states.
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Mobile & Responsive"),
			Title:       "Polish Task Detail Drawer touch scrolling on iOS Safari",
			Description: text("Prevent background scroll bleed and verify file upload picker sizing on narrow viewports."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(2),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("DevOps & Launch"),
			Title:       "Benchmark PostgreSQL connection pool under concurrent loads",
			Description: text("Measure p95 latency across /dashboard and PATCH /tasks/{id} during burst WebSocket reconnects."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(3),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Customer Onboarding"),
			Title:       "Draft interactive demo walkthrough for new teams",
			Description: text("Highlight Kanban board, live Reverb badge, ⌘B sidebar rail, and task detail drawer."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(4),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Customer Onboarding"),
			Title:       "Add one-click demo credentials helper on Login",
			Description: text("Verify Fill demo populates demo@example.com safely without auto-submitting."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(0),
		},

		// --- TO DO (9 tasks, including 2 uncategorized) ---
		{
			UserID:      user.ID,
			ProjectID:   projRef("Largo Core API"),
			Title:       "Add cursor pagination to List View API response",
			Description: text("Support workspaces with 500+ tasks while keeping KPI summary counts accurate."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(5),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Largo Core API"),
			Title:       "Add due-date reminder job to database queue",
			Description: text("Schedule daily digest check for tasks due within 24 hours via commands/schedule.go."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(7),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Design System & UI"),
			Title:       "Add keyboard shortcuts help modal (?)",
			Description: text("Document ⌘B sidebar toggle, quick-create N shortcut, and Escape drawer dismissal."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(8),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Real-Time Sync"),
			Title:       "Display subtle reconnecting banner after offline drop",
			Description: text("Surface automatic Echo reconnection feedback when laptop wakes from sleep."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(6),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Mobile & Responsive"),
			Title:       "Support swipe-right status advance on mobile cards",
			Description: text("Offer accessible button fallback alongside quick status select on touch devices."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(10),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("DevOps & Launch"),
			Title:       "Configure GitHub Actions CI for Go tests & Vite check",
			Description: text("Run go vet, go test ./..., svelte-check, and vp check on every pull request."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(4),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Customer Onboarding"),
			Title:       "Create README screenshots in both light and dark themes",
			Description: text("Capture desktop and split-auth previews showing Largo's indigo brand identity."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(9),
		},
		{
			UserID:      user.ID,
			ProjectID:   nil,
			Title:       "Prepare quarterly product roadmap review notes",
			Description: text("Summarize customer feedback from beta workspaces and prioritize Q2 milestones."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(14),
		},
		{
			UserID:      user.ID,
			ProjectID:   nil,
			Title:       "Document local developer onboarding checklist",
			Description: text("Keep quick-start notes fresh for Docker Postgres 5434, Reverb 8085, and Air hot reload."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityLow,
			DueDate:     nil,
		},
	}

	for i := range samples {
		if err := model.Create(ctx, &samples[i]); err != nil {
			return err
		}
	}

	// 32 subtasks across 10 tasks (index references match samples slice above).
	subtasks := []models.Subtask{
		// Task 0 (Done): Set up PostgreSQL & forward-only migrations
		{TaskID: samples[0].ID, Title: "Configure compose.yaml PostgreSQL 16 on port 5434", Completed: true},
		{TaskID: samples[0].ID, Title: "Verify forward-only migrations 000000..000009", Completed: true},
		{TaskID: samples[0].ID, Title: "Confirm RefreshDatabase isolation in tests", Completed: true},

		// Task 4 (Done): Implement zero-FOUC dark & light mode switching
		{TaskID: samples[4].ID, Title: "Add pre-render color-scheme script in app.html", Completed: true},
		{TaskID: samples[4].ID, Title: "Bind @custom-variant dark to meta[name=color-scheme]", Completed: true},
		{TaskID: samples[4].ID, Title: "Build 3-state Appearance selector in Settings", Completed: true},

		// Task 8 (In Progress): Audit task & attachment ownership policies
		{TaskID: samples[8].ID, Title: "Verify UpdateTask & DeleteTask enforce user_id match", Completed: true},
		{TaskID: samples[8].ID, Title: "Verify private disk downloads reject foreign users with 403", Completed: true},
		{TaskID: samples[8].ID, Title: "Audit comment deletion authorization edge cases", Completed: true},
		{TaskID: samples[8].ID, Title: "Run full ownership regression suite", Completed: false},

		// Task 9 (In Progress): Refine Kanban drag-and-drop card micro-interactions
		{TaskID: samples[9].ID, Title: "Fix drag from To Do column when clicking nested controls", Completed: true},
		{TaskID: samples[9].ID, Title: "Preserve scroll position during optimistic column move", Completed: true},
		{TaskID: samples[9].ID, Title: "Improve active drop-zone ring contrast in dark mode", Completed: false},
		{TaskID: samples[9].ID, Title: "Verify keyboard status dropdown parity", Completed: false},

		// Task 10 (In Progress): Optimize Inertia Live prop throttling on rapid updates
		{TaskID: samples[10].ID, Title: "Measure WebSocket payload size on task updates", Completed: true},
		{TaskID: samples[10].ID, Title: "Exclude originating tab via X-Socket-ID header", Completed: true},
		{TaskID: samples[10].ID, Title: "Test burst updates across 3 simultaneous browser tabs", Completed: false},

		// Task 11 (In Progress): Polish Task Detail Drawer touch scrolling on iOS Safari
		{TaskID: samples[11].ID, Title: "Lock body scroll cleanly while drawer is open", Completed: true},
		{TaskID: samples[11].ID, Title: "Verify attachment upload max 10MB validation feedback", Completed: false},
		{TaskID: samples[11].ID, Title: "Test subtask toggle tap targets on 375px width", Completed: false},

		// Task 12 (In Progress): Benchmark PostgreSQL connection pool under concurrent loads
		{TaskID: samples[12].ID, Title: "Inspect slow query plans on tasks + projects eager load", Completed: true},
		{TaskID: samples[12].ID, Title: "Record baseline p95 dashboard render timing", Completed: false},
		{TaskID: samples[12].ID, Title: "Document recommended pool settings in README", Completed: false},

		// Task 15 (To Do): Add cursor pagination to List View API response
		{TaskID: samples[15].ID, Title: "Benchmark list view with 500 seeded tasks", Completed: false},
		{TaskID: samples[15].ID, Title: "Preserve KPI totals across paginated slices", Completed: false},
		{TaskID: samples[15].ID, Title: "Update Inertia LoadMore integration tests", Completed: false},

		// Task 20 (To Do): Configure GitHub Actions CI for Go tests & Vite check
		{TaskID: samples[20].ID, Title: "Add Postgres 16 service container to workflow", Completed: false},
		{TaskID: samples[20].ID, Title: "Run go vet and go test -count=1 ./...", Completed: false},
		{TaskID: samples[20].ID, Title: "Run npm run types:check, check, and build", Completed: false},

		// Task 22 (To Do): Prepare quarterly product roadmap review notes
		{TaskID: samples[22].ID, Title: "Collect velocity metrics from beta workspaces", Completed: true},
		{TaskID: samples[22].ID, Title: "Prioritize shared team workspaces & invites", Completed: false},
		{TaskID: samples[22].ID, Title: "Schedule roadmap sync with design & engineering", Completed: false},
	}
	for i := range subtasks {
		if err := model.Create(ctx, &subtasks[i]); err != nil {
			return err
		}
	}

	// 16 comments across 10 tasks.
	comments := []models.Comment{
		{
			TaskID: samples[0].ID,
			UserID: user.ID,
			Body:   "Docker PostgreSQL 16 is running cleanly on host port 5434 with all 10 migrations applied.",
		},
		{
			TaskID: samples[4].ID,
			UserID: user.ID,
			Body:   "Confirmed zero flash on hard reload when switching between System, Light, and Dark modes.",
		},
		{
			TaskID: samples[6].ID,
			UserID: user.ID,
			Body:   "Added ⌘B / Ctrl+B shortcut and floating tooltips when the desktop sidebar is collapsed.",
		},
		{
			TaskID: samples[8].ID,
			UserID: user.ID,
			Body:   "All cross-tenant PATCH and DELETE requests are covered by feature tests and return 403.",
		},
		{
			TaskID: samples[8].ID,
			UserID: user.ID,
			Body:   "Double-checked attachment download route: missing storage file cleanly surfaces 404 without leaking path details.",
		},
		{
			TaskID: samples[9].ID,
			UserID: user.ID,
			Body:   "Wrapping interactive buttons inside e.target.closest() check resolved the To Do column drag issue.",
		},
		{
			TaskID: samples[9].ID,
			UserID: user.ID,
			Body:   "Next up: verify drop-zone border ring visibility against both #09090B dark canvas and slate-50 light canvas.",
		},
		{
			TaskID: samples[10].ID,
			UserID: user.ID,
			Body:   "Reverb WebSocket sync is active on port 8085; excluding the active tab via X-Socket-ID prevents duplicate flashes.",
		},
		{
			TaskID: samples[10].ID,
			UserID: user.ID,
			Body:   "Need to verify behavior when three browser tabs drag cards within the same 300ms throttle window.",
		},
		{
			TaskID: samples[11].ID,
			UserID: user.ID,
			Body:   "Tested file upload progress indicator with PDF and PNG fixtures up to 8 MB.",
		},
		{
			TaskID: samples[12].ID,
			UserID: user.ID,
			Body:   "WithCount(\"tasks\") and With(\"project\") keep dashboard queries flat without N+1 round trips.",
		},
		{
			TaskID: samples[13].ID,
			UserID: user.ID,
			Body:   "Expanded dummy dataset gives new evaluators realistic Kanban, filter, and drawer states right after login.",
		},
		{
			TaskID: samples[15].ID,
			UserID: user.ID,
			Body:   "Let's keep Kanban board unpaginated per column and scope pagination strictly to List View.",
		},
		{
			TaskID: samples[20].ID,
			UserID: user.ID,
			Body:   "Make sure CI caches both Go modules and npm dependencies to keep workflow runs under 90 seconds.",
		},
		{
			TaskID: samples[22].ID,
			UserID: user.ID,
			Body:   "Top requested Q2 features so far: shared team boards, task assignees, and recurring due dates.",
		},
		{
			TaskID: samples[23].ID,
			UserID: user.ID,
			Body:   "Updated README with Largo hero banner, clone URL (rachmadep/largo), and verification commands.",
		},
	}
	for i := range comments {
		if err := model.Create(ctx, &comments[i]); err != nil {
			return err
		}
	}

	// 4 private file attachments stored via storage.Put so download links work immediately.
	attachments := []seedAttachmentSpec{
		{
			TaskIndex: 8,
			Name:      "largo-security-audit.md",
			Path:      "attachments/seed-largo-security-audit.md",
			MimeType:  "text/markdown; charset=utf-8",
			Contents:  "# Largo Ownership Policy Checklist\n\n- UpdateTask: user.ID == task.UserID\n- DeleteTask: user.ID == task.UserID\n- UpdateProject / DeleteProject: user.ID == project.UserID\n- Private attachment downloads verify task ownership before streaming from local disk.\n",
		},
		{
			TaskIndex: 9,
			Name:      "largo-design-tokens.json",
			Path:      "attachments/seed-largo-design-tokens.json",
			MimeType:  "application/json",
			Contents:  "{\n  \"brand\": \"Largo\",\n  \"tagline\": \"Calm momentum for real-time work.\",\n  \"indigoPrimary\": \"#4338CA\",\n  \"accentSky\": \"#38BDF8\",\n  \"surfaceDark\": \"#09090B\",\n  \"surfaceLight\": \"#F8FAFC\"\n}\n",
		},
		{
			TaskIndex: 10,
			Name:      "reverb-sync-checklist.txt",
			Path:      "attachments/seed-reverb-sync-checklist.txt",
			MimeType:  "text/plain; charset=utf-8",
			Contents:  "Largo Reverb Real-Time Checklist\n- Server port: 8085\n- Channel: private-workspace.{user}\n- Event: WorkspaceUpdated\n- Origin tab excluded with broadcast.ToOthers(r) + X-Socket-ID\n",
		},
		{
			TaskIndex: 13,
			Name:      "onboarding-release-notes.md",
			Path:      "attachments/seed-onboarding-release-notes.md",
			MimeType:  "text/markdown; charset=utf-8",
			Contents:  "# Largo v1.0 Onboarding Notes\n\n1. Sign in with demo@example.com / password (or click Fill demo).\n2. Toggle sidebar with the header button or ⌘B.\n3. Switch themes from the top bar or Settings -> Appearance.\n",
		},
	}

	for _, spec := range attachments {
		data := []byte(spec.Contents)
		if err := storage.Put(ctx, spec.Path, data); err != nil {
			return err
		}
		record := models.Attachment{
			TaskID:   samples[spec.TaskIndex].ID,
			UserID:   user.ID,
			Name:     spec.Name,
			Path:     spec.Path,
			MimeType: spec.MimeType,
			Size:     int64(len(data)),
		}
		if err := model.Create(ctx, &record); err != nil {
			return err
		}
	}

	readAt := today.Add(-3 * time.Hour)
	overdueURL := "/dashboard?task=" + strconv.FormatInt(samples[10].ID, 10)
	dueTodayURL := "/dashboard?task=" + strconv.FormatInt(samples[8].ID, 10)
	inProgressURL := "/dashboard?task=" + strconv.FormatInt(samples[9].ID, 10)

	notifications := []models.Notification{
		{
			UserID:    user.ID,
			TaskID:    &samples[10].ID,
			Kind:      models.NotificationKindOverdue,
			Title:     "Overdue task: " + samples[10].Title,
			Body:      "Was due yesterday (high priority).",
			ActionURL: &overdueURL,
		},
		{
			UserID:    user.ID,
			TaskID:    &samples[8].ID,
			Kind:      models.NotificationKindDueSoon,
			Title:     "Task due soon: " + samples[8].Title,
			Body:      "Due today (high priority).",
			ActionURL: &dueTodayURL,
		},
		{
			UserID:    user.ID,
			TaskID:    &samples[9].ID,
			Kind:      models.NotificationKindDueSoon,
			Title:     "Task due soon: " + samples[9].Title,
			Body:      "Scheduled for tomorrow (medium priority).",
			ActionURL: &inProgressURL,
			ReadAt:    &readAt,
		},
	}
	for i := range notifications {
		if err := model.Create(ctx, &notifications[i]); err != nil {
			return err
		}
	}

	return nil
}

func seedNadiaWorkspace(ctx context.Context, user models.User) error {
	projectIDs, err := ensureProjects(ctx, user.ID, []seedProjectSpec{
		{
			Name:        "Q1 Growth Campaign",
			Description: "Landing page experiments, activation emails, and launch metrics.",
			Color:       "amber",
		},
		{
			Name:        "Brand & Content",
			Description: "Customer case studies, visual templates, and product release notes.",
			Color:       "violet",
		},
	})
	if err != nil {
		return err
	}

	existingTasks, err := model.Query[models.Task]().WhereEq("user_id", user.ID).Count(ctx)
	if err != nil {
		return err
	}
	if existingTasks > 0 {
		return nil
	}

	today := time.Now()
	dayOffset := func(days int) *string {
		s := today.AddDate(0, 0, days).Format("2006-01-02")
		return &s
	}
	text := func(s string) *string { return &s }
	projRef := func(name string) *int64 {
		id := projectIDs[name]
		return &id
	}

	tasks := []models.Task{
		{
			UserID:      user.ID,
			ProjectID:   projRef("Q1 Growth Campaign"),
			Title:       "Finalize Product Hunt launch assets",
			Description: text("Prepare gallery slides, maker intro video, and live FAQ doc."),
			Status:      models.TaskStatusInProgress,
			Priority:    models.TaskPriorityHigh,
			DueDate:     dayOffset(2),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Brand & Content"),
			Title:       "Publish Largo real-time workflow case study",
			Description: text("Interview early beta engineering team about Kanban + Reverb adoption."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(5),
		},
		{
			UserID:      user.ID,
			ProjectID:   projRef("Q1 Growth Campaign"),
			Title:       "Review onboarding activation funnel metrics",
			Description: text("Compare week-1 retention before and after demo workspace refresh."),
			Status:      models.TaskStatusDone,
			Priority:    models.TaskPriorityMedium,
			DueDate:     dayOffset(-1),
		},
		{
			UserID:      user.ID,
			ProjectID:   nil,
			Title:       "Organize customer interview calendar",
			Description: text("Send scheduling links for 5 upcoming discovery calls."),
			Status:      models.TaskStatusTodo,
			Priority:    models.TaskPriorityLow,
			DueDate:     dayOffset(7),
		},
	}

	for i := range tasks {
		if err := model.Create(ctx, &tasks[i]); err != nil {
			return err
		}
	}

	subtasks := []models.Subtask{
		{TaskID: tasks[0].ID, Title: "Export 1200x630 launch thumbnails", Completed: true},
		{TaskID: tasks[0].ID, Title: "Draft maker first comment", Completed: false},
		{TaskID: tasks[1].ID, Title: "Outline interview questions", Completed: true},
		{TaskID: tasks[1].ID, Title: "Proofread final blog draft", Completed: false},
	}
	for i := range subtasks {
		if err := model.Create(ctx, &subtasks[i]); err != nil {
			return err
		}
	}

	comments := []models.Comment{
		{
			TaskID: tasks[0].ID,
			UserID: user.ID,
			Body:   "Gallery hero slide now matches the indigo Largo banner palette.",
		},
		{
			TaskID: tasks[2].ID,
			UserID: user.ID,
			Body:   "Day-1 activation improved by 18% after adding the 1-click Fill demo helper.",
		},
	}
	for i := range comments {
		if err := model.Create(ctx, &comments[i]); err != nil {
			return err
		}
	}

	return nil
}

func seedSharedCollaboration(ctx context.Context, demoUser, nadiaUser models.User) error {
	sharedSpecs := []struct {
		ProjectName string
		Role        string
	}{
		{ProjectName: "Design System & UI", Role: models.ProjectRoleAdmin},
		{ProjectName: "Real-Time Sync", Role: models.ProjectRoleMember},
	}

	for _, spec := range sharedSpecs {
		project, err := model.Query[models.Project]().
			WhereEq("user_id", demoUser.ID).
			WhereEq("name", spec.ProjectName).
			First(ctx)
		if err != nil {
			if db.IsNotFound(err) {
				continue
			}
			return err
		}

		existingMember, err := model.Query[models.ProjectMember]().
			WhereEq("project_id", project.ID).
			WhereEq("user_id", nadiaUser.ID).
			Count(ctx)
		if err != nil {
			return err
		}
		if existingMember == 0 {
			member := models.ProjectMember{
				ProjectID: project.ID,
				UserID:    nadiaUser.ID,
				Role:      spec.Role,
			}
			if err := model.Create(ctx, &member); err != nil {
				return err
			}
		}

		tasks, err := model.Query[models.Task]().
			WhereEq("project_id", project.ID).
			OrderBy("id").
			Get(ctx)
		if err != nil {
			return err
		}
		for i, task := range tasks {
			if task.AssigneeID != nil {
				continue
			}
			assigneeID := demoUser.ID
			if i%2 == 1 {
				assigneeID = nadiaUser.ID
			}
			if err := model.Update(ctx, &task, db.Values{"assignee_id": assigneeID}); err != nil {
				return err
			}
		}
	}

	existingLogs, err := model.Query[models.ActivityLog]().Count(ctx)
	if err != nil {
		return err
	}
	if existingLogs > 0 {
		return nil
	}

	demoProjects, err := model.Query[models.Project]().WhereEq("user_id", demoUser.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}
	demoTasks, err := model.Query[models.Task]().WhereEq("user_id", demoUser.ID).OrderBy("id").Get(ctx)
	if err != nil {
		return err
	}

	text := func(s string) *string { return &s }
	var designProjID, syncProjID, coreProjID *int64
	for i := range demoProjects {
		switch demoProjects[i].Name {
		case "Design System & UI":
			designProjID = &demoProjects[i].ID
		case "Real-Time Sync":
			syncProjID = &demoProjects[i].ID
		case "Largo Core API":
			coreProjID = &demoProjects[i].ID
		}
	}
	var t0ID, t4ID, t9ID, t10ID *int64
	if len(demoTasks) > 10 {
		t0ID = &demoTasks[0].ID
		t4ID = &demoTasks[4].ID
		t9ID = &demoTasks[9].ID
		t10ID = &demoTasks[10].ID
	}

	logs := []models.ActivityLog{
		{
			UserID:       demoUser.ID,
			ProjectID:    coreProjID,
			TaskID:       t0ID,
			Action:       "task.completed",
			SubjectType:  "task",
			SubjectTitle: "Set up PostgreSQL & forward-only migrations",
			Details:      text("Marked as done"),
		},
		{
			UserID:       demoUser.ID,
			ProjectID:    designProjID,
			Action:       "member.invited",
			SubjectType:  "member",
			SubjectTitle: nadiaUser.Name,
			Details:      text("Invited to Design System & UI as admin"),
		},
		{
			UserID:       demoUser.ID,
			ProjectID:    syncProjID,
			Action:       "member.invited",
			SubjectType:  "member",
			SubjectTitle: nadiaUser.Name,
			Details:      text("Invited to Real-Time Sync as member"),
		},
		{
			UserID:       nadiaUser.ID,
			ProjectID:    designProjID,
			TaskID:       t4ID,
			Action:       "task.completed",
			SubjectType:  "task",
			SubjectTitle: "Implement zero-FOUC dark & light mode switching",
			Details:      text("Marked as done"),
		},
		{
			UserID:       demoUser.ID,
			ProjectID:    designProjID,
			TaskID:       t9ID,
			Action:       "attachment.uploaded",
			SubjectType:  "attachment",
			SubjectTitle: "largo-design-tokens.json",
			Details:      text("Uploaded to Refine Kanban drag-and-drop card micro-interactions"),
		},
		{
			UserID:       nadiaUser.ID,
			ProjectID:    syncProjID,
			TaskID:       t10ID,
			Action:       "comment.created",
			SubjectType:  "comment",
			SubjectTitle: "Optimize Inertia Live prop throttling on rapid updates",
			Details:      text("Verified Reverb WebSocket broadcast exclusion with X-Socket-ID."),
		},
	}
	for i := range logs {
		if err := model.Create(ctx, &logs[i]); err != nil {
			return err
		}
	}

	return seedProjectLabels(ctx, demoProjects, demoTasks)
}

func seedProjectLabels(ctx context.Context, demoProjects []models.Project, demoTasks []models.Task) error {
	labelSpecs := []struct {
		Name  string
		Color string
	}{
		{"Backend", "indigo"},
		{"Frontend", "sky"},
		{"Design", "violet"},
		{"Bug", "rose"},
		{"Urgent", "amber"},
		{"Docs", "emerald"},
	}

	labelsByProject := make(map[int64]map[string]models.Label, len(demoProjects))
	for _, proj := range demoProjects {
		existing, err := model.Query[models.Label]().WhereEq("project_id", proj.ID).Get(ctx)
		if err != nil {
			return err
		}
		existingMap := make(map[string]models.Label, len(existing)+len(labelSpecs))
		for _, lbl := range existing {
			existingMap[lbl.Name] = lbl
		}
		for _, spec := range labelSpecs {
			if _, ok := existingMap[spec.Name]; ok {
				continue
			}
			lbl := models.Label{
				ProjectID: proj.ID,
				Name:      spec.Name,
				Color:     spec.Color,
			}
			if err := model.Create(ctx, &lbl); err != nil {
				return err
			}
			existingMap[spec.Name] = lbl
		}
		labelsByProject[proj.ID] = existingMap
	}

	for i := range demoTasks {
		task := demoTasks[i]
		if task.ProjectID == nil {
			continue
		}
		projLabels := labelsByProject[*task.ProjectID]
		var toAttach []models.Label
		switch i % 4 {
		case 0:
			toAttach = []models.Label{projLabels["Backend"]}
		case 1:
			toAttach = []models.Label{projLabels["Frontend"], projLabels["Design"]}
		case 2:
			toAttach = []models.Label{projLabels["Urgent"]}
		case 3:
			toAttach = []models.Label{projLabels["Docs"]}
		}
		if len(toAttach) > 0 {
			if _, err := model.AttachMissing(ctx, &task, toAttach...); err != nil {
				return err
			}
		}
	}

	return nil
}
