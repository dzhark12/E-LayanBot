package app

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"elayan.local/desa/config"
	"elayan.local/desa/internal/domain"
)

func testServer(t *testing.T) *Server {
	t.Helper()
	s, err := New(nil, config.Config{}, nil)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	return s
}

func TestLoginPageLabelsMatchBackend(t *testing.T) {
	s := testServer(t)
	rec := httptest.NewRecorder()
	s.render(rec, "login.html", map[string]string{"Error": ""})
	body := rec.Body.String()
	if strings.Contains(body, "Username atau Email") || strings.Contains(body, "@sabahbalau") {
		t.Error("halaman login masih menyebut email, padahal login hanya memakai nama pengguna")
	}
	if !strings.Contains(body, "Nama pengguna") {
		t.Error("label nama pengguna tidak ditemukan")
	}
	if strings.Contains(body, "form-error-alert") {
		t.Error("kotak galat tampil padahal tidak ada galat")
	}
}

func TestLoginErrorTitle(t *testing.T) {
	s := testServer(t)

	rec := httptest.NewRecorder()
	s.render(rec, "login.html", map[string]string{"Error": "Nama pengguna atau kata sandi salah."})
	if !strings.Contains(rec.Body.String(), "Kredensial Tidak Sesuai") {
		t.Error("judul bawaan galat login hilang")
	}

	rec = httptest.NewRecorder()
	s.renderStatus(rec, http.StatusTooManyRequests, "login.html", map[string]string{
		"ErrorTitle": "Terlalu Banyak Percobaan", "Error": "Coba lagi sekitar 15 menit.",
	})
	if rec.Code != http.StatusTooManyRequests {
		t.Errorf("status = %d, want 429", rec.Code)
	}
	body := rec.Body.String()
	if !strings.Contains(body, "Terlalu Banyak Percobaan") || strings.Contains(body, "Kredensial Tidak Sesuai") {
		t.Error("judul galat 429 tidak sesuai")
	}
	if got := rec.Header().Get("Content-Type"); !strings.HasPrefix(got, "text/html") {
		t.Errorf("Content-Type = %q, want text/html", got)
	}
	if got := rec.Header().Get("Cache-Control"); got != "no-store" {
		t.Errorf("Cache-Control = %q, want no-store", got)
	}
}

func TestDashboardTabCountsIgnoreFilter(t *testing.T) {
	s := testServer(t)
	page := dashboardPage{
		Status: "Menunggu", Query: "domisili", Page: 1, Pages: 1,
		Total:    2, // hasil filter
		Menunggu: 2, Dikerjakan: 3, Selesai: 4, PerluPerbaikan: 5, Ditolak: 6,
		RequestCount:   20, // seluruh permohonan
		RequestVersion: "20:2026-11-18 00:00:00+00",
	}
	rec := httptest.NewRecorder()
	s.render(rec, "dashboard.html", page)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		`>Semua <span class="tab-count">20</span>`,
		`>Perlu perbaikan <span class="tab-count">5</span>`,
		`>Ditolak <span class="tab-count">6</span>`,
		`data-request-version="20:`,
		`placeholder="Cari kode, jenis surat, atau ringkasan..."`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard tidak memuat %q", want)
		}
	}
	if strings.Contains(body, "Cari NIK") {
		t.Error("placeholder masih menjanjikan pencarian NIK")
	}
}

func TestDashboardRegionRendersStandalone(t *testing.T) {
	s := testServer(t)
	page := dashboardPage{Menunggu: 7, RequestCount: 12, Page: 1, Pages: 1}
	rec := httptest.NewRecorder()
	s.render(rec, "dashboard-region", page)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	body := rec.Body.String()
	for _, want := range []string{
		`data-dashboard-region`,
		`data-menunggu="7"`,
		`id="request-list-title"`,
		`class="stats-disclosure"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("region tidak memuat %q", want)
		}
	}
	if strings.Contains(body, "<!doctype html>") {
		t.Error("region partial tidak boleh memuat dokumen penuh")
	}
}

func TestPaginationItemsUseBoundedPageWindow(t *testing.T) {
	tests := []struct {
		name    string
		current int
		total   int
		want    []pageItem
	}{
		{name: "small page count", current: 2, total: 5, want: []pageItem{{Number: 1}, {Number: 2}, {Number: 3}, {Number: 4}, {Number: 5}}},
		{name: "first page", current: 1, total: 10, want: []pageItem{{Number: 1}, {Number: 2}, {Number: 3}, {Number: 4}, {Ellipsis: true}, {Number: 10}}},
		{name: "middle page", current: 5, total: 10, want: []pageItem{{Number: 1}, {Ellipsis: true}, {Number: 4}, {Number: 5}, {Number: 6}, {Ellipsis: true}, {Number: 10}}},
		{name: "last page", current: 10, total: 10, want: []pageItem{{Number: 1}, {Ellipsis: true}, {Number: 7}, {Number: 8}, {Number: 9}, {Number: 10}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := paginationItems(tt.current, tt.total)
			if len(got) != len(tt.want) {
				t.Fatalf("paginationItems() returned %d items, want %d: %#v", len(got), len(tt.want), got)
			}
			for i := range got {
				if got[i] != tt.want[i] {
					t.Errorf("paginationItems()[%d] = %#v, want %#v", i, got[i], tt.want[i])
				}
			}
		})
	}
}

func TestDashboardPaginationRendersNumberedNavigation(t *testing.T) {
	s := testServer(t)
	page := dashboardPage{
		Page: 2, Pages: 10, Query: "domisili", Status: "Menunggu",
		PageItems: paginationItems(2, 10),
	}
	rec := httptest.NewRecorder()
	s.render(rec, "dashboard.html", page)
	body := rec.Body.String()
	for _, want := range []string{
		`aria-label="Navigasi halaman permohonan"`,
		`href="/?status=Menunggu&amp;q=domisili&amp;page=1#request-list-title"`,
		`aria-current="page" aria-label="Halaman 2">2</span>`,
		`href="/?status=Menunggu&amp;q=domisili&amp;page=3#request-list-title"`,
		`class="pagination-ellipsis" aria-hidden="true">…</span>`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("navigasi permohonan tidak memuat %q", want)
		}
	}
}

func TestDashboardRatingDistribution(t *testing.T) {
	s := testServer(t)
	rec := httptest.NewRecorder()
	s.render(rec, "dashboard.html", dashboardPage{
		RatingAvg: 4.5, RatingCount: 2, RatingStars: 5,
		RatingDistribution: [5]int{1, 1, 0, 0, 0},
	})
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, body: %s", rec.Code, rec.Body.String())
	}
	for _, want := range []string{
		`<strong>4.5</strong> / 5`,
		`dari 2 penilaian`,
		`max="2" value="1" aria-label="5 bintang, 1 penilaian"`,
		`max="2" value="1" aria-label="4 bintang, 1 penilaian"`,
		`max="2" value="0" aria-label="1 bintang, 0 penilaian"`,
	} {
		if !strings.Contains(rec.Body.String(), want) {
			t.Errorf("ringkasan penilaian tidak memuat %q", want)
		}
	}
}

func TestRepairStatusTransitions(t *testing.T) {
	if !canTransition(domain.Diperbaiki, domain.PerluPerbaikan) {
		t.Error("admin should be able to request another repair after reviewing a submission")
	}
	if canTransition(domain.PerluPerbaikan, domain.Diperbaiki) {
		t.Error("admin should not mark a repair as submitted on behalf of the resident")
	}
	if !canTransition(domain.Diperbaiki, domain.Dikerjakan) {
		t.Error("admin should be able to continue processing after the repair is reviewed")
	}
}

func TestRepairReviewStatusIsVisibleButNotAnAdminAction(t *testing.T) {
	s := testServer(t)
	rec := httptest.NewRecorder()
	s.render(rec, "detail.html", detailPage{
		Request:  domain.Permohonan{ID: "request-id", Kode: "TM00009", Status: domain.Diperbaiki},
		Statuses: domain.Statuses,
	})
	body := rec.Body.String()
	if !strings.Contains(body, `<option value="Diperbaiki" selected>Diperbaiki · menunggu pemeriksaan</option>`) {
		t.Error("detail page should show the repair submission as awaiting admin review")
	}
	if strings.Count(body, `value="Diperbaiki"`) != 1 {
		t.Error("Diperbaiki should not be offered as a status that admin can set")
	}
}

func TestSettingsFAQDeleteForm(t *testing.T) {
	s := testServer(t)
	page := settingsPage{
		CSRF: "token-uji",
		FAQs: []faqSetting{{ID: 7, Question: "Jam buka?", Answer: "08.00", Keywords: []string{"jam buka"}, Active: true}},
	}
	rec := httptest.NewRecorder()
	s.render(rec, "settings.html", page)
	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d", rec.Code)
	}
	body := rec.Body.String()
	for _, want := range []string{
		`action="/settings/faq/delete"`,
		`data-delete-faq="faq-delete-7"`,
		`id="faq-delete-7"`,
		`name="csrf" value="token-uji"`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("halaman settings tidak memuat %q", want)
		}
	}
	if strings.Contains(body, "data-deactivate-faq") {
		t.Error("tombol lama (nonaktifkan lewat ikon hapus) masih ada")
	}
}

func TestAdminPagesLoadTypeScaleLast(t *testing.T) {
	s := testServer(t)
	pages := map[string]any{
		"dashboard.html": dashboardPage{Pages: 1, Page: 1},
		"settings.html":  settingsPage{},
	}
	for name, data := range pages {
		rec := httptest.NewRecorder()
		s.render(rec, name, data)
		body := rec.Body.String()
		scale := strings.Index(body, "/static/type-scale.css")
		figma := strings.Index(body, "/static/figma-ui.css")
		if scale < 0 || scale < figma {
			t.Errorf("%s: type-scale.css harus dimuat setelah figma-ui.css (scale=%d figma=%d)", name, scale, figma)
		}
	}
}

func TestTypeScaleFontPairing(t *testing.T) {
	raw, err := assets.ReadFile("static/type-scale.css")
	if err != nil {
		t.Fatalf("type-scale.css tidak tertanam: %v", err)
	}
	css := string(raw)
	for _, want := range []string{
		`--ts-font-head: "Plus Jakarta Sans"`,
		`--ts-font-body: Inter`,
		`.admin-page { font-family: var(--ts-font-body)`,
		`.admin-page .brand strong,`,
	} {
		if !strings.Contains(css, want) {
			t.Errorf("type-scale.css tidak memuat %q", want)
		}
	}
	// Seluruh font yang dirujuk harus punya berkas lokal (CSP hanya mengizinkan 'self').
	app, err := assets.ReadFile("static/app.css")
	if err != nil {
		t.Fatal(err)
	}
	for _, family := range []string{`font-family:Inter;`, `font-family:"Plus Jakarta Sans";`} {
		if !strings.Contains(string(app), "@font-face{"+family) {
			t.Errorf("app.css tidak mendeklarasikan @font-face untuk %s", family)
		}
	}
	for _, file := range []string{"static/fonts/inter-latin-var.woff2", "static/fonts/plus-jakarta-sans-latin-var.woff2"} {
		if _, err := assets.ReadFile(file); err != nil {
			t.Errorf("berkas font %s tidak tertanam: %v", file, err)
		}
	}
}

func TestLoginPageLoadsTypeScale(t *testing.T) {
	s := testServer(t)
	rec := httptest.NewRecorder()
	s.render(rec, "login.html", map[string]string{"Error": ""})
	if !strings.Contains(rec.Body.String(), "/static/type-scale.css") {
		t.Error("halaman login belum memuat type-scale.css")
	}
}

func TestDashboardEmeraldLayoutElements(t *testing.T) {
	s := testServer(t)
	page := dashboardPage{
		User: adminUser{Username: "Admin Desa", Role: "Administrator"},
		Page: 1, Pages: 10, Total: 48, RequestCount: 48, Menunggu: 8,
		Requests: []domain.Permohonan{
			{ID: "req-1", Kode: "SB-2026-048", JenisKode: "SK", JenisNama: "Surat Keterangan", Ringkasan: "Permohonan surat keterangan domisili", Status: domain.Menunggu},
		},
	}
	rec := httptest.NewRecorder()
	s.render(rec, "dashboard.html", page)
	body := rec.Body.String()
	for _, want := range []string{
		`class="admin-page dashboard-page dashboard-emerald"`,
		`/static/dashboard-emerald.css`,
		`/static/img/pinggiran-gajah.png`,
		`/static/img/bawahan-siger-baru.png`,
		`/static/img/network-home-surat.svg`,
		`class="queue-focus"`,
		`permohonan menunggu ditinjau`,
		`data-nav-toggle`,
	} {
		if !strings.Contains(body, want) {
			t.Errorf("dashboard.html tidak memuat %q", want)
		}
	}
	for _, unwanted := range []string{
		`/static/img/siger-lampung.png`,
	} {
		if strings.Contains(body, unwanted) {
			t.Errorf("dashboard.html tidak seharusnya memuat %q", unwanted)
		}
	}
}
