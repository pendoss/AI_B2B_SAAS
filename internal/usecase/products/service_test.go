package products

import (
	"context"
	"errors"
	"testing"

	"github.com/google/uuid"

	"git.k.larek.tech/larek-tech/ai-b2b-saas/internal/repository/catalog"
)

type fakeOverrides struct {
	status         string
	written, found bool
	err            error
	changed        int
	gotIDs         []uuid.UUID
	gotVisible     bool
	manyCalls      int
}

func (f *fakeOverrides) SetVisible(_ context.Context, _, _ uuid.UUID, visible bool) (string, bool, bool, error) {
	f.gotVisible = visible
	return f.status, f.written, f.found, f.err
}

func (f *fakeOverrides) SetReviewsVisible(_ context.Context, _, _ uuid.UUID, visible bool) (bool, error) {
	f.gotVisible = visible
	return f.found, f.err
}

func (f *fakeOverrides) SetVisibleMany(_ context.Context, _ uuid.UUID, ids []uuid.UUID, visible bool) (int, error) {
	f.manyCalls++
	f.gotIDs, f.gotVisible = ids, visible
	return f.changed, f.err
}

type fakeReader struct {
	d     catalog.Detail
	found bool
	err   error
}

func (f fakeReader) Get(context.Context, uuid.UUID, uuid.UUID) (catalog.Detail, bool, error) {
	return f.d, f.found, f.err
}

func TestSetVisible(t *testing.T) {
	ctx, ws, id := context.Background(), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	dbErr := errors.New("db down")
	product := catalog.Detail{ID: id, Visible: true, Status: "active"}

	cases := []struct {
		name    string
		o       fakeOverrides
		r       fakeReader
		visible bool
		want    error
	}{
		{"показать активный", fakeOverrides{status: "active", written: true, found: true}, fakeReader{d: product, found: true}, true, nil},
		{"скрыть архивный можно", fakeOverrides{status: "archived", written: true, found: true}, fakeReader{d: product, found: true}, false, nil},
		{"показать архивный нельзя", fakeOverrides{status: "archived", found: true}, fakeReader{}, true, ErrArchived},
		{"чужой или нет такого", fakeOverrides{}, fakeReader{}, true, ErrNotFound},
		{"сбой записи", fakeOverrides{err: dbErr}, fakeReader{}, true, dbErr},
		{"сбой чтения", fakeOverrides{status: "active", written: true, found: true}, fakeReader{err: dbErr}, true, dbErr},
		{"удалён после записи", fakeOverrides{status: "active", written: true, found: true}, fakeReader{}, true, ErrNotFound},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			o := c.o
			d, err := (&Service{Overrides: &o, Catalog: c.r}).SetVisible(ctx, ws, id, c.visible)
			if !errors.Is(err, c.want) {
				t.Fatalf("err = %v, want %v", err, c.want)
			}
			if o.gotVisible != c.visible {
				t.Fatalf("visible passed = %v", o.gotVisible)
			}
			if c.want == nil && d.ID != id {
				t.Fatalf("detail = %+v", d)
			}
		})
	}
}

func TestSetReviewsVisible(t *testing.T) {
	ctx, ws, id := context.Background(), uuid.Must(uuid.NewV7()), uuid.Must(uuid.NewV7())
	dbErr := errors.New("db down")
	for _, c := range []struct {
		name string
		o    fakeOverrides
		want error
	}{
		{"выключить", fakeOverrides{found: true}, nil},
		{"чужой или нет такого", fakeOverrides{}, ErrNotFound},
		{"сбой записи", fakeOverrides{err: dbErr}, dbErr},
	} {
		o := c.o
		d, err := (&Service{Overrides: &o, Catalog: fakeReader{d: catalog.Detail{ID: id}, found: true}}).SetReviewsVisible(ctx, ws, id, false)
		if !errors.Is(err, c.want) || (c.want == nil && d.ID != id) || o.gotVisible {
			t.Fatalf("%s: %+v %v", c.name, d, err)
		}
	}
}

func TestSetVisibleMany(t *testing.T) {
	ctx, ws := context.Background(), uuid.Must(uuid.NewV7())

	o := &fakeOverrides{changed: 3}
	if n, err := (&Service{Overrides: o}).SetVisibleMany(ctx, ws, nil, true); n != 3 || err != nil || o.gotIDs != nil || !o.gotVisible {
		t.Fatalf("all: n=%d err=%v ids=%v", n, err, o.gotIDs)
	}

	// Пустой список — ничего не делать, а не «все товары».
	o = &fakeOverrides{changed: 36}
	if n, err := (&Service{Overrides: o}).SetVisibleMany(ctx, ws, []uuid.UUID{}, false); n != 0 || err != nil || o.manyCalls != 0 {
		t.Fatalf("empty ids: n=%d err=%v calls=%d", n, err, o.manyCalls)
	}

	ids := []uuid.UUID{uuid.Must(uuid.NewV7())}
	o = &fakeOverrides{changed: 1}
	if n, _ := (&Service{Overrides: o}).SetVisibleMany(ctx, ws, ids, false); n != 1 || len(o.gotIDs) != 1 || o.gotVisible {
		t.Fatalf("ids: n=%d got=%v", n, o.gotIDs)
	}

	dbErr := errors.New("db down")
	if _, err := (&Service{Overrides: &fakeOverrides{err: dbErr}}).SetVisibleMany(ctx, ws, nil, true); !errors.Is(err, dbErr) {
		t.Fatalf("db error: %v", err)
	}
}
