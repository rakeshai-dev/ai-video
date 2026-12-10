package handlers

import (
	"database/sql"
	"fmt"
	"math"
	"net/http"
	"regexp"
	"strconv"
	"strings"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/config"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/middleware"
	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
)

type PlanTierDef struct {
	ID                string   `json:"id"`
	Name              string   `json:"name"`
	Eyebrow           string   `json:"eyebrow"`
	BadgeText         string   `json:"badgeText"`
	PriceMonthlyUSD   int      `json:"priceMonthlyUsd"`
	BillingSubtext    string   `json:"billingSubtext"`
	MonthlyCreditsCap int      `json:"monthlyCreditsCap"`
	Rank              int      `json:"rank"`
	Featured          bool     `json:"featured,omitempty"`
	FeaturedBanner    string   `json:"featuredBanner,omitempty"`
	Description       string   `json:"description"`
	CTALabel          string   `json:"ctaLabel"`
	Features          []string `json:"features"`
}

type TopUpPackDef struct {
	ID                  string `json:"id"`
	Credits             int    `json:"credits"`
	PriceUSD            int    `json:"priceUsd"`
	PerCreditLabel      string `json:"perCreditLabel"`
	EstimatedReelsLabel string `json:"estimatedReelsLabel"`
	PriceLabel          string `json:"priceLabel"`
	Badge               string `json:"badge,omitempty"`
}

var planTiersCatalog = []PlanTierDef{
	{
		ID:                "starter_free",
		Name:              "Starter Free",
		Eyebrow:           "Free Onboarding",
		BadgeText:         "15 CR Gift",
		PriceMonthlyUSD:   0,
		BillingSubtext:    "/ month (Free Forever)",
		MonthlyCreditsCap: 15,
		Rank:              0,
		Description:       "Ideal for sandbox experimentation, rapid script prototyping, and testing dynamic Remotion composition.",
		CTALabel:          "Switch to Starter Free",
		Features: []string{
			"15 Starter video credits (One-time gift)",
			"1080p H.264 standard MP4 export",
			"Microsoft Edge Neural TTS (100% Free Unlimited)",
			"1 Connected Instagram Reels Account",
			"60fps browser timeline live preview engine",
		},
	},
	{
		ID:                "creator_pro",
		Name:              "Creator Pro",
		Eyebrow:           "Recommended",
		BadgeText:         "100 CR / Mo",
		PriceMonthlyUSD:   29,
		BillingSubtext:    "/ month (Billed monthly)",
		MonthlyCreditsCap: 100,
		Rank:              1,
		Featured:          true,
		FeaturedBanner:    "Most Popular • Best for Educators",
		Description:       "For solo creators, viral educators, and publishers shipping daily educational micro-content.",
		CTALabel:          "Upgrade to Creator Pro",
		Features: []string{
			"100 Video credits per month (~50 high-retention 60s Reels)",
			"ElevenLabs Pro custom voice cloning integration",
			"Full custom Brand Kit & procedurally colored vectors",
			"Autonomous Meta Graph API v21.0 Instagram scheduler",
			"Watermark-optional 1080p crisp render output",
			"Priority Cloudflare R2 worker queue pipeline",
		},
	},
	{
		ID:                "educator_studio",
		Name:              "Educator Studio",
		Eyebrow:           "Multi-Seat Fleet",
		BadgeText:         "Scale & Multi-Tenant",
		PriceMonthlyUSD:   79,
		BillingSubtext:    "/ month (Billed monthly)",
		MonthlyCreditsCap: 350,
		Rank:              2,
		Description:       "Designed for multi-creator collectives, academic course authors, and production marketing agencies.",
		CTALabel:          "Switch to Studio Tier",
		Features: []string{
			"350 Video credits per month (~175 full Reels)",
			"5 Isolated per-member creator workspaces",
			"Bulk CSV prompt & textbook topic syllabus importer",
			"Multi-account Instagram Reels publishing engine",
			"Dedicated webhook API & Priority Render Cluster node",
			"24/7 dedicated engineering support & custom SLA",
		},
	},
}

var topUpPacksCatalog = []TopUpPackDef{
	{
		ID:                  "25_cr",
		Credits:             25,
		PriceUSD:            9,
		PerCreditLabel:      "$0.36 / cr",
		EstimatedReelsLabel: "~12 high-retention 60s Reels",
		PriceLabel:          "$9 Starter Top-Up Pack",
	},
	{
		ID:                  "60_cr",
		Credits:             60,
		PriceUSD:            19,
		PerCreditLabel:      "$0.31 / cr",
		EstimatedReelsLabel: "~30 high-retention 60s Reels",
		PriceLabel:          "$19 Creator Top-Up Pack",
		Badge:               "Popular Top-Up",
	},
	{
		ID:                  "150_cr",
		Credits:             150,
		PriceUSD:            39,
		PerCreditLabel:      "$0.26 / cr • Best Val",
		EstimatedReelsLabel: "~75 high-retention 60s Reels",
		PriceLabel:          "$39 Studio Top-Up Pack",
	},
}

func findPlanTier(id string) (PlanTierDef, bool) {
	for _, p := range planTiersCatalog {
		if p.ID == id {
			return p, true
		}
	}
	return planTiersCatalog[0], false
}

func findTopUpPack(id string) (TopUpPackDef, bool) {
	for _, p := range topUpPacksCatalog {
		if p.ID == id {
			return p, true
		}
	}
	return TopUpPackDef{}, false
}

var reDollarAmount = regexp.MustCompile(`\$(\d+(?:\.\d+)?)`)

func classifyLedgerRow(id string, delta int, reason string) (string, string) {
	lid := strings.ToLower(id)
	lrs := strings.ToLower(reason)
	if strings.Contains(lid, "refund") || strings.Contains(lrs, "refund") {
		return "refund", "Refunded"
	}
	if delta < 0 {
		return "render", "Settled"
	}
	if delta == 0 {
		return "tier_event", "Plan Sync"
	}
	return "grant", "Confirmed"
}

type ledgerItem struct {
	ID           string  `json:"id"`
	UserID       string  `json:"userId"`
	Delta        int     `json:"delta"`
	BalanceAfter int     `json:"balanceAfter"`
	Reason       string  `json:"reason"`
	ProjectID    *string `json:"projectId"`
	ProjectTitle *string `json:"projectTitle"`
	Category     string  `json:"category"`
	StatusLabel  string  `json:"statusLabel"`
	CreatedAt    string  `json:"createdAt"`
}

func (s *Server) buildBillingOverview(userID, filter, query string) (map[string]any, []ledgerItem, error) {
	var planTier, createdAt string
	var creditsBalance int
	err := s.DB.QueryRow("SELECT plan_tier, credits_balance, created_at FROM users WHERE id = ?", userID).
		Scan(&planTier, &creditsBalance, &createdAt)
	if err != nil {
		return nil, nil, err
	}

	planDef, _ := findPlanTier(planTier)

	rows, err := s.DB.Query(`
		SELECT cl.id, cl.user_id, cl.delta, cl.balance_after, cl.reason, cl.project_id, cl.created_at,
		       vp.title
		FROM credit_ledger cl
		LEFT JOIN video_projects vp ON vp.id = cl.project_id AND vp.user_id = cl.user_id
		WHERE cl.user_id = ?
		ORDER BY cl.created_at DESC, cl.rowid DESC`, userID)
	if err != nil {
		return nil, nil, err
	}
	defer rows.Close()

	allEntries := []ledgerItem{}
	totalMinted := 0
	totalSpent := 0
	totalRefunded := 0
	usdSpent := 0.0

	for rows.Next() {
		var (
			id, uID, reason, cAt string
			delta, bal           int
			projID, projTitle    sql.NullString
		)
		if rows.Scan(&id, &uID, &delta, &bal, &reason, &projID, &cAt, &projTitle) != nil {
			continue
		}
		cat, stLabel := classifyLedgerRow(id, delta, reason)
		if cat == "refund" && delta > 0 {
			totalRefunded += delta
		} else if delta > 0 {
			totalMinted += delta
			if m := reDollarAmount.FindStringSubmatch(reason); len(m) == 2 {
				if v, err := strconv.ParseFloat(m[1], 64); err == nil {
					usdSpent += v
				}
			}
		} else if delta < 0 {
			totalSpent += -delta
		}

		var pidPtr, ptPtr *string
		if projID.Valid && projID.String != "" {
			v := projID.String
			pidPtr = &v
		}
		if projTitle.Valid && projTitle.String != "" {
			v := projTitle.String
			ptPtr = &v
		}

		allEntries = append(allEntries, ledgerItem{
			ID:           id,
			UserID:       uID,
			Delta:        delta,
			BalanceAfter: bal,
			Reason:       reason,
			ProjectID:    pidPtr,
			ProjectTitle: ptPtr,
			Category:     cat,
			StatusLabel:  stLabel,
			CreatedAt:    cAt,
		})
	}

	var completedCount int
	var totalDurMs, totalFrames int64
	_ = s.DB.QueryRow(`
		SELECT COUNT(*), COALESCE(SUM(duration_ms), 0), COALESCE(SUM(total_frames), 0)
		FROM renders WHERE user_id = ? AND status = 'completed'`, userID).
		Scan(&completedCount, &totalDurMs, &totalFrames)

	qLower := strings.ToLower(strings.TrimSpace(query))
	filtered := []ledgerItem{}
	for _, entry := range allEntries {
		if filter == "grants" && entry.Category != "grant" {
			continue
		}
		if filter == "renders" && entry.Category != "render" {
			continue
		}
		if filter == "refunds" && entry.Category != "refund" {
			continue
		}
		if qLower != "" {
			pid := ""
			if entry.ProjectID != nil {
				pid = *entry.ProjectID
			}
			pt := ""
			if entry.ProjectTitle != nil {
				pt = *entry.ProjectTitle
			}
			haystack := strings.ToLower(strings.Join([]string{entry.ID, entry.Reason, pid, pt, entry.StatusLabel}, " "))
			if !strings.Contains(haystack, qLower) {
				continue
			}
		}
		filtered = append(filtered, entry)
	}

	resetsInDays := 28
	if t, parseErr := time.Parse(time.RFC3339Nano, createdAt); parseErr == nil {
		days := int(math.Max(0, math.Floor(time.Since(t).Hours()/24.0)))
		resetsInDays = 30 - (days % 30)
	}

	allocPct := int(math.Round((float64(creditsBalance) / float64(planDef.MonthlyCreditsCap)) * 100.0))
	if allocPct < 0 {
		allocPct = 0
	}
	if allocPct > 100 {
		allocPct = 100
	}

	overview := map[string]any{
		"telemetry": map[string]any{
			"creditsBalance":         creditsBalance,
			"planTier":               planDef.ID,
			"planName":               planDef.Name,
			"planCapCredits":         planDef.MonthlyCreditsCap,
			"allocationRemainingPct": allocPct,
			"totalMintedCredits":     totalMinted,
			"totalSpentCredits":      totalSpent,
			"totalRefundedCredits":   totalRefunded,
			"estimatedUsdSpent":      usdSpent,
			"completedRendersCount":  completedCount,
			"totalRenderDurationMs":  totalDurMs,
			"totalRenderedFrames":    totalFrames,
			"stripeLiveConfigured":   config.IsRealStripeKey(s.Cfg.StripeSecretKey),
			"resetsInDays":           resetsInDays,
		},
		"plans":            planTiersCatalog,
		"topUpPacks":       topUpPacksCatalog,
		"ledger":           filtered,
		"totalLedgerCount": len(allEntries),
	}
	return overview, filtered, nil
}

func escapeCSVCell(val string) string {
	if strings.ContainsAny(val, "\",\r\n") {
		return `"` + strings.ReplaceAll(val, `"`, `""`) + `"`
	}
	return val
}

func (s *Server) HandleGetCreditLedger(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())
	filter := r.URL.Query().Get("filter")
	switch filter {
	case "grants", "renders", "refunds":
	default:
		filter = "all"
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	format := strings.ToLower(strings.TrimSpace(r.URL.Query().Get("format")))

	overview, filtered, err := s.buildBillingOverview(u.ID, filter, q)
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to load credit ledger.")
		return
	}

	if format == "csv" {
		var sb strings.Builder
		sb.WriteString("Timestamp_UTC,Tx_Hash,Category,Event_Description,Project_ID,Project_Title,Delta_Credits,Balance_After,Status\r\n")
		for _, item := range filtered {
			pid := ""
			if item.ProjectID != nil {
				pid = *item.ProjectID
			}
			pt := ""
			if item.ProjectTitle != nil {
				pt = *item.ProjectTitle
			}
			row := []string{
				escapeCSVCell(item.CreatedAt),
				escapeCSVCell(item.ID),
				escapeCSVCell(item.Category),
				escapeCSVCell(item.Reason),
				escapeCSVCell(pid),
				escapeCSVCell(pt),
				strconv.Itoa(item.Delta),
				strconv.Itoa(item.BalanceAfter),
				escapeCSVCell(item.StatusLabel),
			}
			sb.WriteString(strings.Join(row, ",") + "\r\n")
		}

		dateStamp := time.Now().UTC().Format("2006-01-02")
		slug := u.WorkspaceSlug
		if slug == "" {
			slug = u.ID
		}
		filename := fmt.Sprintf("animora-credit-ledger-%s-%s.csv", slug, dateStamp)

		w.Header().Set("Content-Type", "text/csv; charset=utf-8")
		w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="%s"`, filename))
		w.Header().Set("Cache-Control", "no-store")
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(sb.String()))
		return
	}

	w.Header().Set("Cache-Control", "no-store")
	writeJSON(w, http.StatusOK, overview)
}

func (s *Server) HandleTopUpCredits(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())

	var body struct {
		Pack string `json:"pack"`
	}
	_ = decodeJSON(r, &body)

	packID := strings.TrimSpace(body.Pack)
	if packID == "" {
		packID = "60_cr"
	}
	pack, ok := findTopUpPack(packID)
	if !ok {
		writeError(w, http.StatusBadRequest, "Invalid credit top-up pack.")
		return
	}

	txHex, _ := security.RandomHex(5)
	txID := "tx_topup_" + txHex
	nowIso := time.Now().UTC().Format(time.RFC3339Nano)

	tx, err := s.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to begin credit top-up transaction.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var curBal int
	if err := tx.QueryRow("SELECT credits_balance FROM users WHERE id = ?", u.ID).Scan(&curBal); err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}

	nextBal := curBal + pack.Credits
	_, _ = tx.Exec("UPDATE users SET credits_balance = ?, updated_at = ? WHERE id = ?", nextBal, nowIso, u.ID)
	_, _ = tx.Exec(`
		INSERT INTO credit_ledger (id, user_id, delta, balance_after, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		txID, u.ID, pack.Credits, nextBal,
		fmt.Sprintf("Credit Top-Up: +%d CR (%s)", pack.Credits, pack.PriceLabel),
		nowIso,
	)

	if err := tx.Commit(); err != nil {
		writeError(w, http.StatusInternalServerError, "Failed to commit credit top-up.")
		return
	}

	overview, _, _ := s.buildBillingOverview(u.ID, "all", "")
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "credited",
		"txId":           txID,
		"pack":           pack,
		"creditsAdded":   pack.Credits,
		"creditsBalance": nextBal,
		"overview":       overview,
	})
}

func (s *Server) HandleChangePlan(w http.ResponseWriter, r *http.Request) {
	u := middleware.UserFromContext(r.Context())

	var body struct {
		PlanTier string `json:"planTier"`
	}
	if err := decodeJSON(r, &body); err != nil {
		writeError(w, http.StatusBadRequest, "Invalid planTier.")
		return
	}

	targetPlan, ok := findPlanTier(strings.TrimSpace(body.PlanTier))
	if !ok {
		writeError(w, http.StatusBadRequest, "Invalid planTier. Expected starter_free, creator_pro, or educator_studio.")
		return
	}

	nowIso := time.Now().UTC().Format(time.RFC3339Nano)
	tx, err := s.DB.Begin()
	if err != nil {
		writeError(w, http.StatusInternalServerError, "Transaction failed.")
		return
	}
	defer func() { _ = tx.Rollback() }()

	var curTier string
	var curBal int
	if err := tx.QueryRow("SELECT plan_tier, credits_balance FROM users WHERE id = ?", u.ID).Scan(&curTier, &curBal); err != nil {
		writeError(w, http.StatusNotFound, "User not found.")
		return
	}

	curDef, _ := findPlanTier(curTier)
	if curDef.ID == targetPlan.ID {
		_ = tx.Commit()
		overview, _, _ := s.buildBillingOverview(u.ID, "all", "")
		writeJSON(w, http.StatusOK, map[string]any{
			"status":         "unchanged",
			"txId":           nil,
			"previousPlan":   curDef.ID,
			"planTier":       targetPlan.ID,
			"planName":       targetPlan.Name,
			"creditsAdded":   0,
			"creditsBalance": curBal,
			"overview":       overview,
		})
		return
	}

	isUpgrade := targetPlan.Rank > curDef.Rank
	creditsAdded := 0
	if isUpgrade {
		creditsAdded = targetPlan.MonthlyCreditsCap
	}
	nextBal := curBal + creditsAdded
	txHex, _ := security.RandomHex(5)
	txID := "tx_plan_" + txHex

	reason := fmt.Sprintf("Plan Tier Switch: %s ($%d/mo • Existing balance retained)", targetPlan.Name, targetPlan.PriceMonthlyUSD)
	if isUpgrade {
		reason = fmt.Sprintf("Plan Upgrade: %s (+%d CR • $%d/mo)", targetPlan.Name, creditsAdded, targetPlan.PriceMonthlyUSD)
	}

	_, _ = tx.Exec("UPDATE users SET plan_tier = ?, credits_balance = ?, updated_at = ? WHERE id = ?",
		targetPlan.ID, nextBal, nowIso, u.ID)
	_, _ = tx.Exec(`
		INSERT INTO credit_ledger (id, user_id, delta, balance_after, reason, created_at)
		VALUES (?, ?, ?, ?, ?, ?)`,
		txID, u.ID, creditsAdded, nextBal, reason, nowIso,
	)
	_ = tx.Commit()

	overview, _, _ := s.buildBillingOverview(u.ID, "all", "")
	writeJSON(w, http.StatusOK, map[string]any{
		"status":         "updated",
		"txId":           txID,
		"previousPlan":   curDef.ID,
		"planTier":       targetPlan.ID,
		"planName":       targetPlan.Name,
		"creditsAdded":   creditsAdded,
		"creditsBalance": nextBal,
		"overview":       overview,
	})
}
