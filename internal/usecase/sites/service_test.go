package sites

import (
	"context"
	"encoding/json"
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/blocks"
	repo "git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/sites"
)

type fakeRepo struct {
	kind         string
	found        bool
	missing      []int64
	asked        []int64
	saved        []byte
	theme        []byte
	themeErr     error
	missingMedia []string
}

func (f *fakeRepo) Get(context.Context, uuid.UUID) (repo.Site, error) {
	return repo.Site{Theme: f.theme}, nil
}
func (f *fakeRepo) MissingMedia(_ context.Context, _ uuid.UUID, files []string) ([]string, error) {
	return f.missingMedia, nil
}
func (f *fakeRepo) SetTheme(_ context.Context, _ uuid.UUID, theme []byte) error {
	f.theme = theme
	return f.themeErr
}
func (f *fakeRepo) PageKind(context.Context, uuid.UUID, uuid.UUID) (string, bool, error) {
	return f.kind, f.found, nil
}
func (f *fakeRepo) SaveBlocks(_ context.Context, _, id uuid.UUID, b []byte) (repo.Page, bool, error) {
	f.saved = b
	return repo.Page{ID: id, Blocks: b}, true, nil
}
func (f *fakeRepo) MissingNmIDs(_ context.Context, _ uuid.UUID, ids []int64) ([]int64, error) {
	f.asked = ids
	return f.missing, nil
}

func TestSavePage(t *testing.T) {
	ctx, ws, page := context.Background(), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())

	svc := &Service{Repo: &fakeRepo{}}
	if _, err := svc.SavePage(ctx, ws, page, nil); !errors.Is(err, ErrPageNotFound) {
		t.Fatalf("foreign page: %v", err)
	}

	// Товары не из магазина — ошибка у того блока, где они выбраны.
	f := &fakeRepo{kind: "catalog", found: true, missing: []int64{7}}
	list := []blocks.Block{
		{ID: "a", Type: "product_grid", V: 1, Props: map[string]any{"source": map[string]any{"kind": "manual", "nmIds": []any{5.0, 7.0}}}},
		{ID: "b", Type: "product_grid", V: 1, Props: map[string]any{"source": map[string]any{"kind": "manual", "nmIds": []any{5.0}}}},
	}
	_, err := (&Service{Repo: f}).SavePage(ctx, ws, page, list)
	var invalid blocks.Errors
	if !errors.As(err, &invalid) || len(invalid) != 1 || invalid[0].BlockID != "a" || f.saved != nil {
		t.Fatalf("missing nmIDs: %v", err)
	}

	// Проверка формы до записи; при успехе props без значения — пустой объект.
	f = &fakeRepo{kind: "catalog", found: true}
	if _, err := (&Service{Repo: f}).SavePage(ctx, ws, page, []blocks.Block{{ID: "g", Type: "product_gallery", V: 1}}); !errors.As(err, &invalid) {
		t.Fatalf("gallery on catalog must fail: %v", err)
	}
	p, err := (&Service{Repo: f}).SavePage(ctx, ws, page, []blocks.Block{{ID: "h", Type: "header", V: 1}})
	if err != nil {
		t.Fatal(err)
	}
	var saved []map[string]any
	_ = json.Unmarshal(p.Blocks, &saved)
	if len(saved) != 1 || saved[0]["props"] == nil {
		t.Fatalf("saved = %s", f.saved)
	}
}

// Защитный тест перед переносом поиска чужих товаров в пакет blocks (итерация 2).
func TestSavePageForeignProductsInSeveralBlocks(t *testing.T) {
	ctx, ws, page := context.Background(), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	manual := func(ids ...any) map[string]any {
		return map[string]any{"source": map[string]any{"kind": "manual", "nmIds": ids}}
	}
	f := &fakeRepo{kind: "catalog", found: true, missing: []int64{7, 9}}
	list := []blocks.Block{
		{ID: "a", Type: "product_grid", V: 1, Props: manual(5.0, 7.0)},
		{ID: "t", Type: "text", V: 1, Props: map[string]any{"zeta": 1.0}},
		{ID: "b", Type: "product_grid", V: 1, Props: manual(9.0, 5.0, 7.0)},
		{ID: "c", Type: "product_grid", V: 1, Props: manual(5.0)},
		{ID: "d", Type: "product_grid", V: 1, Props: map[string]any{"source": map[string]any{"kind": "all_visible"}}},
	}
	_, err := (&Service{Repo: f}).SavePage(ctx, ws, page, list)
	var invalid blocks.Errors
	if !errors.As(err, &invalid) {
		t.Fatalf("err = %v", err)
	}
	want := []blocks.FieldError{
		{BlockID: "t", Field: "zeta", Message: "Неизвестное поле"},
		{BlockID: "a", Field: "source", Message: "Этих товаров нет в магазине: [7]"},
		{BlockID: "b", Field: "source", Message: "Этих товаров нет в магазине: [9 7]"},
	}
	if len(invalid) != len(want) {
		t.Fatalf("errors = %v", invalid)
	}
	for i := range want {
		if invalid[i] != want[i] {
			t.Errorf("ошибка %d: %+v, want %+v", i, invalid[i], want[i])
		}
	}
	if got := f.asked; len(got) != 6 || got[0] != 5 || got[1] != 7 || got[2] != 9 || got[5] != 5 {
		t.Errorf("проверялись товары %v", got)
	}
	if f.saved != nil {
		t.Errorf("страница с ошибками сохранена")
	}

	f = &fakeRepo{kind: "catalog", found: true}
	if _, err := (&Service{Repo: f}).SavePage(ctx, ws, page, list[:1]); err != nil {
		t.Fatalf("свои товары: %v", err)
	}
}

func TestSetAccent(t *testing.T) {
	ctx, ws := context.Background(), uuid.Must(uuid.NewV7())
	f := &fakeRepo{}
	site, err := (&Service{Repo: f}).SetAccent(ctx, ws, "#FF8800")
	if err != nil || string(site.Theme) != `{"accent":"#ff8800"}` {
		t.Fatalf("ok: %s %v", site.Theme, err)
	}
	for _, bad := range []string{"", "red", "#fff", "#ff00001", "#gg0000", "ff0000"} {
		if _, err := (&Service{Repo: &fakeRepo{}}).SetAccent(ctx, ws, bad); !errors.Is(err, ErrBadAccent) {
			t.Fatalf("bad accent %q: %v", bad, err)
		}
	}
	dbErr := errors.New("db")
	if _, err := (&Service{Repo: &fakeRepo{themeErr: dbErr}}).SetAccent(ctx, ws, "#047857"); !errors.Is(err, dbErr) {
		t.Fatalf("db: %v", err)
	}
}
