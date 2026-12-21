package db

import (
	"database/sql"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/rakeshai-dev/ai-video/apps/api/internal/security"
	_ "modernc.org/sqlite"
)

func Open(dbPath, vaultSecret string) (*sql.DB, error) {
	if err := os.MkdirAll(filepath.Dir(dbPath), 0755); err != nil {
		return nil, err
	}

	dsn := fmt.Sprintf("file:%s?_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)&_pragma=foreign_keys(ON)", filepath.ToSlash(dbPath))
	conn, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, err
	}

	conn.SetMaxOpenConns(1)
	conn.SetMaxIdleConns(1)

	if err := conn.Ping(); err != nil {
		_ = conn.Close()
		return nil, err
	}

	if err := migrate(conn); err != nil {
		_ = conn.Close()
		return nil, err
	}

	if err := ensureDemoTenants(conn, vaultSecret); err != nil {
		_ = conn.Close()
		return nil, err
	}

	return conn, nil
}

func migrate(conn *sql.DB) error {
	schema := `
	PRAGMA journal_mode = WAL;
	PRAGMA foreign_keys = ON;

	CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY,
		email TEXT UNIQUE NOT NULL,
		full_name TEXT NOT NULL,
		password_hash TEXT NOT NULL,
		password_salt TEXT NOT NULL,
		email_verified INTEGER NOT NULL DEFAULT 0,
		otp_code TEXT,
		otp_expires_at TEXT,
		reset_token TEXT,
		reset_expires_at TEXT,
		failed_login_attempts INTEGER NOT NULL DEFAULT 0,
		locked_until TEXT,
		plan_tier TEXT NOT NULL DEFAULT 'starter_free',
		credits_balance INTEGER NOT NULL DEFAULT 15,
		workspace_slug TEXT UNIQUE,
		timezone TEXT NOT NULL DEFAULT 'Asia/Kolkata',
		niche TEXT NOT NULL DEFAULT 'STEM & Science',
		otp_attempts INTEGER NOT NULL DEFAULT 0,
		demo_seeded INTEGER NOT NULL DEFAULT 0,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL
	);

	CREATE TABLE IF NOT EXISTS sessions (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		token_hash TEXT UNIQUE NOT NULL,
		device_label TEXT NOT NULL DEFAULT 'Web Browser',
		ip_address TEXT NOT NULL DEFAULT '127.0.0.1',
		expires_at TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS credit_ledger (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		delta INTEGER NOT NULL,
		balance_after INTEGER NOT NULL,
		reason TEXT NOT NULL,
		project_id TEXT,
		created_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS brand_kits (
		user_id TEXT PRIMARY KEY,
		primary_color TEXT NOT NULL DEFAULT '#FF4F28',
		secondary_color TEXT NOT NULL DEFAULT '#F59E0B',
		accent_color TEXT NOT NULL DEFAULT '#10B981',
		surface_color TEXT NOT NULL DEFAULT '#09090B',
		display_font TEXT NOT NULL DEFAULT 'Space Grotesk',
		body_font TEXT NOT NULL DEFAULT 'Plus Jakarta Sans',
		subtitle_preset TEXT NOT NULL DEFAULT 'karaoke_highlight',
		default_voice_engine TEXT NOT NULL DEFAULT 'edge_tts',
		default_voice_id TEXT NOT NULL DEFAULT 'en-US-ChristopherNeural',
		watermark_text TEXT NOT NULL DEFAULT '@animora_creator',
		watermark_position TEXT NOT NULL DEFAULT 'top-right',
		watermark_opacity INTEGER NOT NULL DEFAULT 70,
		safe_zone_guides INTEGER NOT NULL DEFAULT 1,
		sync_active_projects INTEGER NOT NULL DEFAULT 1,
		updated_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS social_accounts (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		platform TEXT NOT NULL DEFAULT 'instagram',
		ig_handle TEXT NOT NULL,
		display_name TEXT NOT NULL DEFAULT '',
		ig_user_id TEXT NOT NULL DEFAULT '',
		account_type TEXT NOT NULL DEFAULT 'CREATOR',
		fb_page_name TEXT NOT NULL DEFAULT '',
		fb_page_id TEXT NOT NULL DEFAULT '',
		followers_count INTEGER NOT NULL DEFAULT 14200,
		encrypted_token TEXT NOT NULL,
		sandbox_mode INTEGER NOT NULL DEFAULT 1,
		status TEXT NOT NULL DEFAULT 'active',
		scopes_json TEXT NOT NULL DEFAULT '["instagram_basic","instagram_content_publish","pages_show_list","pages_read_engagement"]',
		token_expires_at TEXT NOT NULL,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS video_projects (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		title TEXT NOT NULL,
		topic_prompt TEXT NOT NULL,
		aspect_ratio TEXT NOT NULL DEFAULT '9:16',
		duration_sec INTEGER NOT NULL DEFAULT 60,
		primary_template TEXT NOT NULL DEFAULT 'diagram_flow',
		voice_engine TEXT NOT NULL DEFAULT 'edge_tts',
		voice_id TEXT NOT NULL DEFAULT 'en-US-ChristopherNeural',
		subtitle_style TEXT NOT NULL DEFAULT 'karaoke_highlight',
		voice_speed REAL NOT NULL DEFAULT 1.0,
		status TEXT NOT NULL DEFAULT 'draft',
		scenes_json TEXT NOT NULL DEFAULT '[]',
		mp4_path TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS renders (
		id TEXT PRIMARY KEY,
		project_id TEXT NOT NULL,
		user_id TEXT NOT NULL,
		aspect_ratio TEXT NOT NULL DEFAULT '9:16',
		fps INTEGER NOT NULL DEFAULT 30,
		status TEXT NOT NULL DEFAULT 'queued',
		progress_pct INTEGER NOT NULL DEFAULT 0,
		current_step TEXT NOT NULL DEFAULT '',
		output_mp4_path TEXT,
		file_size_bytes INTEGER NOT NULL DEFAULT 0,
		duration_ms INTEGER NOT NULL DEFAULT 0,
		total_frames INTEGER NOT NULL DEFAULT 0,
		credits_charged INTEGER NOT NULL DEFAULT 1,
		refund_tx_id TEXT,
		error_message TEXT,
		worker_trace TEXT NOT NULL DEFAULT '[]',
		created_at TEXT NOT NULL,
		completed_at TEXT,
		FOREIGN KEY (project_id) REFERENCES video_projects(id) ON DELETE CASCADE,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS scheduled_posts (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		project_id TEXT NOT NULL,
		render_id TEXT,
		ig_handle TEXT NOT NULL,
		caption TEXT NOT NULL,
		hashtags TEXT NOT NULL DEFAULT '',
		scheduled_for TEXT NOT NULL,
		timezone TEXT NOT NULL DEFAULT 'Asia/Kolkata',
		status TEXT NOT NULL DEFAULT 'scheduled',
		ig_container_id TEXT,
		ig_media_id TEXT,
		ig_permalink TEXT,
		doi_auto_comment INTEGER NOT NULL DEFAULT 0,
		retry_count INTEGER NOT NULL DEFAULT 0,
		error_message TEXT,
		published_at TEXT,
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL DEFAULT '',
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES video_projects(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS user_account_vault (
		user_id TEXT PRIMARY KEY,
		default_export_preset TEXT NOT NULL DEFAULT '1080p60',
		avatar_data_url TEXT,
		totp_enabled INTEGER NOT NULL DEFAULT 0,
		totp_secret_encrypted TEXT,
		totp_pending_secret_encrypted TEXT,
		totp_paired_at TEXT,
		password_updated_at TEXT NOT NULL,
		email_render_complete INTEGER NOT NULL DEFAULT 1,
		email_ig_published INTEGER NOT NULL DEFAULT 1,
		email_daily_digest INTEGER NOT NULL DEFAULT 1,
		email_low_credits INTEGER NOT NULL DEFAULT 1,
		discord_webhook_url TEXT NOT NULL DEFAULT '',
		discord_last_status TEXT,
		slack_webhook_url TEXT NOT NULL DEFAULT '',
		slack_last_status TEXT,
		subscribed_events_json TEXT NOT NULL DEFAULT '["render.success","render.failed","instagram.publish.success","instagram.publish.failed"]',
		webhook_secret_encrypted TEXT NOT NULL,
		api_key_encrypted TEXT NOT NULL,
		api_key_hash TEXT NOT NULL,
		api_key_created_at TEXT NOT NULL,
		byok_gemini_encrypted TEXT,
		byok_elevenlabs_encrypted TEXT,
		updated_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS youtube_accounts (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		channel_id TEXT NOT NULL,
		channel_title TEXT NOT NULL,
		custom_url TEXT NOT NULL DEFAULT '',
		thumbnail_url TEXT NOT NULL DEFAULT '',
		subscriber_count INTEGER NOT NULL DEFAULT 0,
		encrypted_access_token TEXT NOT NULL,
		encrypted_refresh_token TEXT NOT NULL DEFAULT '',
		token_expires_at TEXT NOT NULL,
		status TEXT NOT NULL DEFAULT 'active',
		created_at TEXT NOT NULL,
		updated_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS youtube_publishes (
		id TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		project_id TEXT NOT NULL,
		channel_id TEXT NOT NULL,
		channel_title TEXT NOT NULL,
		title TEXT NOT NULL,
		description TEXT NOT NULL DEFAULT '',
		privacy_status TEXT NOT NULL DEFAULT 'public',
		video_id TEXT NOT NULL,
		video_url TEXT NOT NULL,
		published_at TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE,
		FOREIGN KEY (project_id) REFERENCES video_projects(id) ON DELETE CASCADE
	);

	CREATE TABLE IF NOT EXISTS idempotency_keys (
		key_hash TEXT PRIMARY KEY,
		user_id TEXT NOT NULL,
		method TEXT NOT NULL,
		path TEXT NOT NULL,
		status_code INTEGER NOT NULL,
		response_body TEXT NOT NULL,
		expires_at TEXT NOT NULL,
		created_at TEXT NOT NULL,
		FOREIGN KEY (user_id) REFERENCES users(id) ON DELETE CASCADE
	);
	`
	if _, err := conn.Exec(schema); err != nil {
		return err
	}

	// Idempotent column checks for pre-existing local SQLite databases
	alterIfMissing(conn, "brand_kits", "surface_color", "ALTER TABLE brand_kits ADD COLUMN surface_color TEXT NOT NULL DEFAULT '#09090B'")
	alterIfMissing(conn, "brand_kits", "body_font", "ALTER TABLE brand_kits ADD COLUMN body_font TEXT NOT NULL DEFAULT 'Plus Jakarta Sans'")
	alterIfMissing(conn, "brand_kits", "watermark_opacity", "ALTER TABLE brand_kits ADD COLUMN watermark_opacity INTEGER NOT NULL DEFAULT 70")
	alterIfMissing(conn, "brand_kits", "safe_zone_guides", "ALTER TABLE brand_kits ADD COLUMN safe_zone_guides INTEGER NOT NULL DEFAULT 1")
	alterIfMissing(conn, "brand_kits", "sync_active_projects", "ALTER TABLE brand_kits ADD COLUMN sync_active_projects INTEGER NOT NULL DEFAULT 1")

	alterIfMissing(conn, "scheduled_posts", "render_id", "ALTER TABLE scheduled_posts ADD COLUMN render_id TEXT")
	alterIfMissing(conn, "scheduled_posts", "ig_media_id", "ALTER TABLE scheduled_posts ADD COLUMN ig_media_id TEXT")
	alterIfMissing(conn, "scheduled_posts", "ig_permalink", "ALTER TABLE scheduled_posts ADD COLUMN ig_permalink TEXT")
	alterIfMissing(conn, "scheduled_posts", "timezone", "ALTER TABLE scheduled_posts ADD COLUMN timezone TEXT NOT NULL DEFAULT 'Asia/Kolkata'")
	alterIfMissing(conn, "scheduled_posts", "doi_auto_comment", "ALTER TABLE scheduled_posts ADD COLUMN doi_auto_comment INTEGER NOT NULL DEFAULT 0")
	alterIfMissing(conn, "scheduled_posts", "retry_count", "ALTER TABLE scheduled_posts ADD COLUMN retry_count INTEGER NOT NULL DEFAULT 0")
	alterIfMissing(conn, "scheduled_posts", "published_at", "ALTER TABLE scheduled_posts ADD COLUMN published_at TEXT")
	alterIfMissing(conn, "scheduled_posts", "updated_at", "ALTER TABLE scheduled_posts ADD COLUMN updated_at TEXT NOT NULL DEFAULT ''")

	return nil
}

func alterIfMissing(conn *sql.DB, table, col, ddl string) {
	rows, err := conn.Query(fmt.Sprintf("PRAGMA table_info(%s)", table))
	if err != nil {
		return
	}
	defer rows.Close()
	for rows.Next() {
		var cid int
		var name, ctype string
		var notnull int
		var dflt sql.NullString
		var pk int
		if err := rows.Scan(&cid, &name, &ctype, &notnull, &dflt, &pk); err == nil && name == col {
			return
		}
	}
	_, _ = conn.Exec(ddl)
}

func ensureDemoTenants(conn *sql.DB, vaultSecret string) error {
	now := time.Now().UTC()
	nowIso := now.Format(time.RFC3339Nano)
	exp60d := now.Add(60 * 24 * time.Hour).Format(time.RFC3339Nano)

	type demoSpec struct {
		id      string
		email   string
		name    string
		slug    string
		niche   string
		ig      string
		plan    string
		credits int
	}

	demos := []demoSpec{
		{
			id:      "usr_demo_rohan",
			email:   "rohan@animora.studio",
			name:    "Rohan Patel",
			slug:    "rohan-explains",
			niche:   "STEM & Science",
			ig:      "@rohan_explains",
			plan:    "starter_free",
			credits: 15,
		},
		{
			id:      "usr_demo_alex",
			email:   "alex@finpulse.io",
			name:    "Alex Rivera",
			slug:    "finpulse-io",
			niche:   "Finance & Markets",
			ig:      "@finpulse_daily",
			plan:    "creator_pro",
			credits: 84,
		},
	}

	for _, d := range demos {
		var exists string
		err := conn.QueryRow("SELECT id FROM users WHERE id = ?", d.id).Scan(&exists)
		if err == nil {
			continue
		}

		hash, salt, err := security.HashPassword("Animora#2026!", "")
		if err != nil {
			return err
		}
		encToken, err := security.EncryptAESGCM("EAABsbCS1iHgBO_sandbox_demo_"+d.id, vaultSecret)
		if err != nil {
			return err
		}

		_, _ = conn.Exec(`
			INSERT OR IGNORE INTO users (
				id, email, full_name, password_hash, password_salt, email_verified,
				plan_tier, credits_balance, workspace_slug, timezone, niche, created_at, updated_at
			) VALUES (?, ?, ?, ?, ?, 1, ?, ?, ?, 'Asia/Kolkata', ?, ?, ?)`,
			d.id, d.email, d.name, hash, salt, d.plan, d.credits, d.slug, d.niche, nowIso, nowIso,
		)

		_, _ = conn.Exec(`
			INSERT OR IGNORE INTO brand_kits (user_id, watermark_text, updated_at)
			VALUES (?, ?, ?)`, d.id, d.ig, nowIso)

		_, _ = conn.Exec(`
			INSERT OR IGNORE INTO credit_ledger (id, user_id, delta, balance_after, reason, created_at)
			VALUES (?, ?, ?, ?, 'Starter Account Allocation Grant', ?)`,
			"tx_seed_"+d.id, d.id, d.credits, d.credits, nowIso)

		_, _ = conn.Exec(`
			INSERT OR IGNORE INTO social_accounts (
				id, user_id, platform, ig_handle, display_name, ig_user_id, account_type,
				fb_page_name, fb_page_id, encrypted_token, sandbox_mode, status, token_expires_at, created_at, updated_at
			) VALUES (?, ?, 'instagram', ?, ?, '17841405822304914', 'CREATOR', 'Animora Creator Page', '1049281749201', ?, 1, 'active', ?, ?, ?)`,
			"soc_"+d.id, d.id, d.ig, d.name, encToken, exp60d, nowIso, nowIso)
	}
	return nil
}
