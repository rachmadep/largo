package webhooks

import (
	"crypto/rand"
	"encoding/hex"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"time"

	"go.laravel.com/auth"
	"go.laravel.com/db"
	"go.laravel.com/feature"
	"go.laravel.com/inertia"
	"go.laravel.com/model"
	"go.laravel.com/queue"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/actions"
	"app/features"
	"app/jobs"
	"app/models"
)

type WebhookItem struct {
	ID         int64          `json:"id"`
	ProjectID  int64          `json:"project_id"`
	Name       string         `json:"name"`
	URL        string         `json:"url"`
	Events     []string       `json:"events"`
	Active     bool           `json:"active"`
	CreatedAt  time.Time      `json:"created_at"`
	UpdatedAt  time.Time      `json:"updated_at"`
	Deliveries []DeliveryItem `json:"deliveries"`
}

type DeliveryItem struct {
	ID           int64     `json:"id"`
	WebhookID    int64     `json:"webhook_id"`
	Event        string    `json:"event"`
	StatusCode   *int      `json:"status_code"`
	Success      bool      `json:"success"`
	DurationMs   int       `json:"duration_ms"`
	ResponseBody *string   `json:"response_body"`
	ErrorMessage *string   `json:"error_message"`
	CreatedAt    time.Time `json:"created_at"`
}

type ProjectOption struct {
	ID    int64  `json:"id"`
	Name  string `json:"name"`
	Color string `json:"color"`
}

type WebhookForm struct {
	Name   string   `json:"name"`
	URL    string   `json:"url"`
	Events []string `json:"events"`
	Active *bool    `json:"active"`
}

func (f *WebhookForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Name, rule.Required, rule.Max(120)),
		rule.Field(&f.URL, rule.Required, rule.Max(500)),
		rule.Field(&f.Events, rule.Required),
	)
}

func Index(r *web.Request) *web.Response {
	user := models.CurrentUser(r)

	active, err := feature.For(user).Active(r, features.ProjectWebhooks)
	if err != nil {
		return web.Fail(err)
	}
	if !active {
		return web.Abort(http.StatusNotFound)
	}

	projectIDs, err := models.AccessibleProjectIDs(r, user.ID)
	if err != nil {
		return web.Fail(err)
	}

	var manageableProjects []ProjectOption
	manageableIDs := make([]int64, 0, len(projectIDs))
	if len(projectIDs) > 0 {
		projects, err := model.Query[models.Project]().
			WhereIn("id", projectIDs).
			OrderBy("name").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}
		for _, p := range projects {
			ok, err := models.CanManageProjectID(r, p.ID, user.ID)
			if err != nil {
				return web.Fail(err)
			}
			if ok {
				manageableIDs = append(manageableIDs, p.ID)
				manageableProjects = append(manageableProjects, ProjectOption{
					ID:    p.ID,
					Name:  p.Name,
					Color: p.Color,
				})
			}
		}
	}

	if manageableProjects == nil {
		manageableProjects = []ProjectOption{}
	}

	items := []WebhookItem{}
	if len(manageableIDs) > 0 {
		rawWebhooks, err := model.Query[models.Webhook]().
			WhereIn("project_id", manageableIDs).
			OrderByDesc("id").
			Get(r)
		if err != nil {
			return web.Fail(err)
		}

		webhookIDs := make([]int64, 0, len(rawWebhooks))
		for _, w := range rawWebhooks {
			webhookIDs = append(webhookIDs, w.ID)
		}

		deliveriesByWebhook := map[int64][]DeliveryItem{}
		if len(webhookIDs) > 0 {
			rawDeliveries, err := model.Query[models.WebhookDelivery]().
				WhereIn("webhook_id", webhookIDs).
				OrderByDesc("id").
				Limit(100).
				Get(r)
			if err != nil {
				return web.Fail(err)
			}
			for _, d := range rawDeliveries {
				list := deliveriesByWebhook[d.WebhookID]
				if len(list) >= 10 {
					continue
				}
				deliveriesByWebhook[d.WebhookID] = append(list, DeliveryItem{
					ID:           d.ID,
					WebhookID:    d.WebhookID,
					Event:        d.Event,
					StatusCode:   d.StatusCode,
					Success:      d.Success,
					DurationMs:   d.DurationMs,
					ResponseBody: d.ResponseBody,
					ErrorMessage: d.ErrorMessage,
					CreatedAt:    d.CreatedAt,
				})
			}
		}

		for _, w := range rawWebhooks {
			deliveries := deliveriesByWebhook[w.ID]
			if deliveries == nil {
				deliveries = []DeliveryItem{}
			}
			items = append(items, WebhookItem{
				ID:         w.ID,
				ProjectID:  w.ProjectID,
				Name:       w.Name,
				URL:        w.URL,
				Events:     w.EventList(),
				Active:     w.Active,
				CreatedAt:  w.CreatedAt,
				UpdatedAt:  w.UpdatedAt,
				Deliveries: deliveries,
			})
		}
	}

	return inertia.Render("Webhooks/Index", inertia.Props{
		"projects":         manageableProjects,
		"webhooks":         items,
		"available_events": models.WebhookEvents,
	})
}

func Store(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	if err := auth.Authorize(r, models.ManageWebhooks(&project)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[WebhookForm]()
	if err != nil {
		return web.Fail(err)
	}

	if err := validateWebhookInput(form.URL, form.Events); err != nil {
		return web.Fail(err)
	}

	secret, err := generateWebhookSecret()
	if err != nil {
		return web.Fail(err)
	}

	active := true
	if form.Active != nil {
		active = *form.Active
	}

	webhook := models.Webhook{
		ProjectID: project.ID,
		UserID:    models.CurrentUser(r).ID,
		Name:      strings.TrimSpace(form.Name),
		URL:       strings.TrimSpace(form.URL),
		Secret:    secret,
		Events:    normalizeEvents(form.Events),
		Active:    active,
	}
	if err := model.Create(r, &webhook); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := actions.BroadcastTaskSync(r, models.CurrentUser(r).ID, &projectID, "webhook", "created"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "webhook_secret", secret)
	inertia.Flash(r, "toast", "Webhook created. Copy the signing secret now—it won't be shown again.")
	return web.Back()
}

func Update(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	webhook, err := model.FromRoute[models.Webhook](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}
	if webhook.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ManageWebhook(&webhook)); err != nil {
		return web.Fail(err)
	}

	form, err := r.Validate[WebhookForm]()
	if err != nil {
		return web.Fail(err)
	}
	if err := validateWebhookInput(form.URL, form.Events); err != nil {
		return web.Fail(err)
	}

	active := webhook.Active
	if form.Active != nil {
		active = *form.Active
	}

	if err := model.Update(r, &webhook, db.Values{
		"name":   strings.TrimSpace(form.Name),
		"url":    strings.TrimSpace(form.URL),
		"events": normalizeEvents(form.Events),
		"active": active,
	}); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := actions.BroadcastTaskSync(r, models.CurrentUser(r).ID, &projectID, "webhook", "updated"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Webhook updated.")
	return web.Back()
}

func Destroy(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	webhook, err := model.FromRoute[models.Webhook](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}
	if webhook.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ManageWebhook(&webhook)); err != nil {
		return web.Fail(err)
	}

	if err := model.Delete(r, &webhook); err != nil {
		return web.Fail(err)
	}

	projectID := project.ID
	if err := actions.BroadcastTaskSync(r, models.CurrentUser(r).ID, &projectID, "webhook", "deleted"); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Webhook deleted.")
	return web.Back()
}

func TestPing(r *web.Request) *web.Response {
	project, err := model.FromRoute[models.Project](r, "project")
	if err != nil {
		return web.Fail(err)
	}
	webhook, err := model.FromRoute[models.Webhook](r, "webhook")
	if err != nil {
		return web.Fail(err)
	}
	if webhook.ProjectID != project.ID {
		return web.Abort(http.StatusNotFound)
	}
	if err := auth.Authorize(r, models.ManageWebhook(&webhook)); err != nil {
		return web.Fail(err)
	}

	if _, err := queue.Dispatch(r, jobs.DeliverWebhook{
		WebhookID: webhook.ID,
		Event:     "webhook.ping",
		Payload: map[string]any{
			"message":      "Hello from Largo webhooks!",
			"project_name": project.Name,
			"triggered_by": models.CurrentUser(r).Email,
		},
	}); err != nil {
		return web.Fail(err)
	}

	inertia.Flash(r, "toast", "Test webhook ping queued.")
	return web.Back()
}

func validateWebhookInput(rawURL string, events []string) error {
	parsed, err := url.ParseRequestURI(strings.TrimSpace(rawURL))
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
		return &web.InputError{
			Fields: validation.Errors{{
				Field:    "url",
				Messages: []string{"Webhook URL must be a valid http:// or https:// address."},
			}},
		}
	}

	clean := normalizeEvents(events)
	if clean == "" {
		return &web.InputError{
			Fields: validation.Errors{{
				Field:    "events",
				Messages: []string{"Select at least one valid webhook event."},
			}},
		}
	}

	for _, ev := range strings.Split(clean, ",") {
		if !slices.Contains(models.WebhookEvents, ev) {
			return &web.InputError{
				Fields: validation.Errors{{
					Field:    "events",
					Messages: []string{"Unknown webhook event: " + ev},
				}},
			}
		}
	}

	return nil
}

func normalizeEvents(events []string) string {
	seen := map[string]bool{}
	out := make([]string, 0, len(events))
	for _, ev := range events {
		trimmed := strings.TrimSpace(ev)
		if trimmed != "" && !seen[trimmed] {
			seen[trimmed] = true
			out = append(out, trimmed)
		}
	}
	return strings.Join(out, ",")
}

func generateWebhookSecret() (string, error) {
	buf := make([]byte, 24)
	if _, err := rand.Read(buf); err != nil {
		return "", err
	}
	return "whsec_" + hex.EncodeToString(buf), nil
}
