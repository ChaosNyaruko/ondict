package syncmerge

import (
	"context"
	"path/filepath"
	"testing"

	"time"

	"github.com/ncruces/go-sqlite3"
	"github.com/stretchr/testify/require"

	"github.com/ChaosNyaruko/ondict/store"
)

// ---------------------------------------------------------------------------
// Pure helpers — table-driven tests.
// ---------------------------------------------------------------------------

func TestMergeWordbankRow_TableDriven(t *testing.T) {
	cases := []struct {
		name     string
		existing *store.WordbankRow
		incoming store.WordbankRow
		want     store.WordbankRow
		wantAct  action
	}{
		{
			name:     "insert when not present",
			existing: nil,
			incoming: store.WordbankRow{Word: "alpha", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-01-01T00:00:00Z"},
			want:     store.WordbankRow{Word: "alpha", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-01-01T00:00:00Z"},
			wantAct:  actionInsert,
		},
		{
			name:     "incoming newer wins; create_time = MIN",
			existing: &store.WordbankRow{Word: "a", CreateTime: "2024-06-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			incoming: store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			want:     store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			wantAct:  actionUpdate,
		},
		{
			name:     "existing newer wins; create_time still = MIN",
			existing: &store.WordbankRow{Word: "a", CreateTime: "2024-06-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			incoming: store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			want:     store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			wantAct:  actionUpdate, // create_time changed
		},
		{
			name:     "exactly equal — noop",
			existing: &store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			incoming: store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			want:     store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			wantAct:  actionNoop,
		},
		{
			name:     "incoming tombstone with newer update_time wins",
			existing: &store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			incoming: store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z", DeletedAt: "2024-12-01T00:00:00Z"},
			want:     store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z", DeletedAt: "2024-12-01T00:00:00Z"},
			wantAct:  actionUpdate,
		},
		{
			name:     "incoming tombstone with older update_time loses (resurrection-by-readd preserved)",
			existing: &store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			incoming: store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z", DeletedAt: "2024-06-01T00:00:00Z"},
			want:     store.WordbankRow{Word: "a", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			wantAct:  actionNoop,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			present := tc.existing != nil
			var ex store.WordbankRow
			if present {
				ex = *tc.existing
			}
			got, act := mergeWordbankRow(ex, present, tc.incoming)
			require.Equal(t, tc.wantAct, act)
			require.Equal(t, tc.want, got)
		})
	}
}

func TestMergeHistoryRow_TableDriven(t *testing.T) {
	cases := []struct {
		name     string
		existing *store.HistoryRow
		incoming store.HistoryRow
		want     store.HistoryRow
		wantAct  action
	}{
		{
			name:     "insert when not present",
			existing: nil,
			incoming: store.HistoryRow{Word: "doctor", Count: 3, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-01-01T00:00:00Z"},
			want:     store.HistoryRow{Word: "doctor", Count: 3, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-01-01T00:00:00Z"},
			wantAct:  actionInsert,
		},
		{
			name:     "count is MAX even when existing wins by update_time",
			existing: &store.HistoryRow{Word: "doctor", Count: 9, CreateTime: "2024-06-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			incoming: store.HistoryRow{Word: "doctor", Count: 12, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			want:     store.HistoryRow{Word: "doctor", Count: 12, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			wantAct:  actionUpdate,
		},
		{
			name:     "count is MAX when incoming wins by update_time too",
			existing: &store.HistoryRow{Word: "doctor", Count: 7, CreateTime: "2024-06-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			incoming: store.HistoryRow{Word: "doctor", Count: 5, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			want:     store.HistoryRow{Word: "doctor", Count: 7, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z"},
			wantAct:  actionUpdate,
		},
		{
			name:     "exact equality — noop",
			existing: &store.HistoryRow{Word: "doctor", Count: 4, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			incoming: store.HistoryRow{Word: "doctor", Count: 4, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			want:     store.HistoryRow{Word: "doctor", Count: 4, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			wantAct:  actionNoop,
		},
		{
			name:     "tombstone propagation respects update_time",
			existing: &store.HistoryRow{Word: "doctor", Count: 4, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"},
			incoming: store.HistoryRow{Word: "doctor", Count: 4, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z", DeletedAt: "2024-12-01T00:00:00Z"},
			want:     store.HistoryRow{Word: "doctor", Count: 4, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z", DeletedAt: "2024-12-01T00:00:00Z"},
			wantAct:  actionUpdate,
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			present := tc.existing != nil
			var ex store.HistoryRow
			if present {
				ex = *tc.existing
			}
			got, act := mergeHistoryRow(ex, present, tc.incoming)
			require.Equal(t, tc.wantAct, act)
			require.Equal(t, tc.want, got)
		})
	}
}

// ---------------------------------------------------------------------------
// End-to-end tests against real SQLite stores.
// ---------------------------------------------------------------------------

func openTempWordbank(t *testing.T, name string) *store.SQLiteWordbank {
	t.Helper()
	wb, err := store.OpenSQLiteWordbank(filepath.Join(t.TempDir(), name))
	require.NoError(t, err)
	t.Cleanup(func() { _ = wb.Close() })
	return wb
}

func openTempHistory(t *testing.T, name string) *store.SQLiteHistory {
	t.Helper()
	h, err := store.OpenSQLiteHistory(filepath.Join(t.TempDir(), name))
	require.NoError(t, err)
	t.Cleanup(func() { _ = h.Close() })
	return h
}

func TestMergeWordbank_EndToEnd(t *testing.T) {
	ctx := context.Background()
	dst := openTempWordbank(t, "dst.db")
	src := openTempWordbank(t, "src.db")

	require.NoError(t, dst.Upsert(ctx, store.WordbankRow{
		Word: "shared", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z",
	}))
	require.NoError(t, dst.Upsert(ctx, store.WordbankRow{
		Word: "dst-only", CreateTime: "2024-02-01T00:00:00Z", UpdateTime: "2024-07-01T00:00:00Z",
	}))

	require.NoError(t, src.Upsert(ctx, store.WordbankRow{
		Word: "shared", CreateTime: "2023-12-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z",
	}))
	require.NoError(t, src.Upsert(ctx, store.WordbankRow{
		Word: "src-only", CreateTime: "2024-03-01T00:00:00Z", UpdateTime: "2024-03-01T00:00:00Z",
	}))

	stats, err := MergeWordbank(ctx, dst, src)
	require.NoError(t, err)
	require.Equal(t, 1, stats.Inserted, "src-only must be inserted")
	require.Equal(t, 1, stats.Updated, "shared must be updated")
	require.Equal(t, 0, stats.Unchanged)

	rows, err := dst.ListSince(ctx, parseTimeStr(""))
	require.NoError(t, err)
	require.Len(t, rows, 3)
	byWord := map[string]store.WordbankRow{}
	for _, r := range rows {
		byWord[r.Word] = r
	}
	require.Equal(t, "2023-12-01T00:00:00Z", byWord["shared"].CreateTime, "shared.create_time = MIN")
	require.Equal(t, "2024-12-01T00:00:00Z", byWord["shared"].UpdateTime, "shared.update_time = MAX")
}

func TestMergeWordbank_IsIdempotent(t *testing.T) {
	ctx := context.Background()
	dst := openTempWordbank(t, "dst.db")
	src := openTempWordbank(t, "src.db")

	require.NoError(t, src.Upsert(ctx, store.WordbankRow{
		Word: "alpha", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-01-01T00:00:00Z",
	}))

	first, err := MergeWordbank(ctx, dst, src)
	require.NoError(t, err)
	require.Equal(t, 1, first.Inserted)

	second, err := MergeWordbank(ctx, dst, src)
	require.NoError(t, err)
	require.Equal(t, 0, second.Inserted)
	require.Equal(t, 0, second.Updated)
	require.Equal(t, 1, second.Unchanged, "second merge must be a pure no-op")
}

func TestMergeWordbankCaseVariantsRespectLWW(t *testing.T) {
	ctx := context.Background()
	dst := openTempWordbank(t, "destination.db")
	src := openTempWordbank(t, "source.db")
	deleted := store.WordbankRow{
		Word: "Apple", CreateTime: "2024-06-01T00:00:00Z",
		UpdateTime: "2024-12-01T00:00:00Z", DeletedAt: "2024-12-01T00:00:00Z",
	}
	incoming := store.WordbankRow{
		Word: "apple", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-07-01T00:00:00Z",
	}
	require.NoError(t, dst.Upsert(ctx, deleted))
	require.NoError(t, src.Upsert(ctx, incoming))

	stats, err := MergeWordbank(ctx, dst, src)
	require.NoError(t, err)
	require.Zero(t, stats.Inserted)
	rows, err := dst.ListSince(ctx, time.Time{})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, deleted.DeletedAt, rows[0].DeletedAt, "older case variant must not resurrect a tombstone")
	require.Equal(t, deleted.UpdateTime, rows[0].UpdateTime)
	require.Equal(t, incoming.CreateTime, rows[0].CreateTime, "earliest creation must still be preserved")

	// A genuinely newer re-add must win, without changing the stored spelling.
	incoming.UpdateTime = "2025-01-01T00:00:00Z"
	require.NoError(t, src.Upsert(ctx, incoming))
	_, err = MergeWordbank(ctx, dst, src)
	require.NoError(t, err)
	rows, err = dst.ListSince(ctx, time.Time{})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Empty(t, rows[0].DeletedAt)
	require.Equal(t, incoming.UpdateTime, rows[0].UpdateTime)
	require.Equal(t, "Apple", rows[0].Word)

	// Casing alone must not trigger another write on subsequent syncs.
	stats, err = MergeWordbank(ctx, dst, src)
	require.NoError(t, err)
	require.Equal(t, Stats{Unchanged: 1}, stats)
	again, err := dst.ListSince(ctx, time.Time{})
	require.NoError(t, err)
	require.Equal(t, rows, again)
}

func TestMergeWordbankKeepsDistinctUnicodeWords(t *testing.T) {
	ctx := context.Background()
	dst := openTempWordbank(t, "destination.db")
	src := openTempWordbank(t, "source.db")
	deleted := store.WordbankRow{
		Word: "ÄPFEL", CreateTime: "2024-01-01T00:00:00Z",
		UpdateTime: "2024-12-01T00:00:00Z", DeletedAt: "2024-12-01T00:00:00Z",
	}
	require.NoError(t, dst.Upsert(ctx, deleted))
	for _, word := range []string{"Äpfel", "äpfel"} {
		require.NoError(t, src.Upsert(ctx, store.WordbankRow{
			Word: word, CreateTime: deleted.CreateTime, UpdateTime: "2024-06-01T00:00:00Z",
		}))
	}
	_, err := MergeWordbank(ctx, dst, src)
	require.NoError(t, err)
	rows, err := dst.ListSince(ctx, time.Time{})
	require.NoError(t, err)
	require.Len(t, rows, 2)
	byWord := make(map[string]store.WordbankRow, len(rows))
	for _, row := range rows {
		byWord[row.Word] = row
	}
	require.Contains(t, byWord, "ÄPFEL")
	require.Contains(t, byWord, "äpfel")
	require.Equal(t, deleted.DeletedAt, byWord["ÄPFEL"].DeletedAt)
	require.Empty(t, byWord["äpfel"].DeletedAt)
}

func TestMergeWordbankEmbeddedNULIdentity(t *testing.T) {
	for _, tc := range []struct {
		name       string
		sourceWord string
		wantRows   int
	}{
		{name: "equal length ignores suffix after NUL", sourceWord: "apple\x00y", wantRows: 1},
		{name: "different length remains distinct", sourceWord: "apple\x00yy", wantRows: 2},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ctx := context.Background()
			dst := openTempWordbank(t, "destination.db")
			src := openTempWordbank(t, "source.db")
			deleted := store.WordbankRow{
				Word: "Apple\x00x", CreateTime: "2024-01-01T00:00:00Z",
				UpdateTime: "2024-12-01T00:00:00Z", DeletedAt: "2024-12-01T00:00:00Z",
			}
			require.NoError(t, dst.Upsert(ctx, deleted))
			require.NoError(t, src.Upsert(ctx, store.WordbankRow{
				Word: tc.sourceWord, CreateTime: deleted.CreateTime, UpdateTime: "2024-06-01T00:00:00Z",
			}))
			_, err := MergeWordbank(ctx, dst, src)
			require.NoError(t, err)
			rows, err := dst.ListSince(ctx, time.Time{})
			require.NoError(t, err)
			require.Len(t, rows, tc.wantRows)
			byWord := make(map[string]store.WordbankRow, len(rows))
			for _, row := range rows {
				byWord[row.Word] = row
			}
			require.Contains(t, byWord, deleted.Word)
			require.Equal(t, deleted.DeletedAt, byWord[deleted.Word].DeletedAt)
		})
	}
}

func TestMergeHistory_CountIsMAX_NotSUM(t *testing.T) {
	ctx := context.Background()
	dst := openTempHistory(t, "dst.db")
	src := openTempHistory(t, "src.db")

	require.NoError(t, dst.Upsert(ctx, store.HistoryRow{
		Word: "doctor", Count: 5, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z",
	}))
	require.NoError(t, src.Upsert(ctx, store.HistoryRow{
		Word: "doctor", Count: 5, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z",
	}))

	_, err := MergeHistory(ctx, dst, src)
	require.NoError(t, err)
	_, err = MergeHistory(ctx, dst, src)
	require.NoError(t, err) // running twice must still produce count = 5.

	rows, err := dst.List(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, 5, rows[0].Count, "count must be MAX, not SUM (ADR D3)")
}

func TestMergeHistory_TombstonePropagates(t *testing.T) {
	ctx := context.Background()
	dst := openTempHistory(t, "dst.db")
	src := openTempHistory(t, "src.db")

	require.NoError(t, dst.Upsert(ctx, store.HistoryRow{
		Word: "doctor", Count: 5, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z",
	}))
	require.NoError(t, src.Upsert(ctx, store.HistoryRow{
		Word: "doctor", Count: 5, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-12-01T00:00:00Z",
		DeletedAt: "2024-12-01T00:00:00Z",
	}))

	stats, err := MergeHistory(ctx, dst, src)
	require.NoError(t, err)
	require.Equal(t, 1, stats.TombstonesPropagated)

	live, err := dst.List(ctx)
	require.NoError(t, err)
	require.Empty(t, live, "tombstoned row must not be in live List()")
}

func TestStats_Add(t *testing.T) {
	a := Stats{Inserted: 1, Updated: 2, Unchanged: 3, TombstonesPropagated: 4}
	b := Stats{Inserted: 10, Updated: 20, Unchanged: 30, TombstonesPropagated: 40}
	got := a.Add(b)
	require.Equal(t, Stats{Inserted: 11, Updated: 22, Unchanged: 33, TombstonesPropagated: 44}, got)
}

// These wrappers interleave a second connection's write immediately after
// the merge reads its destination. There are no scheduling sleeps: a zero
// busy timeout makes a competing writer return BUSY while the lock is held.
type interleavedWordbank struct {
	store.WordbankStore
	afterRead func()
}

func (w interleavedWordbank) ListSince(ctx context.Context, since time.Time) ([]store.WordbankRow, error) {
	rows, err := w.WordbankStore.ListSince(ctx, since)
	if err == nil {
		w.afterRead()
	}
	return rows, err
}

func (w interleavedWordbank) Update(ctx context.Context, merge func([]store.WordbankRow) ([]store.WordbankRow, error)) error {
	return w.WordbankStore.Update(ctx, func(rows []store.WordbankRow) ([]store.WordbankRow, error) {
		w.afterRead()
		return merge(rows)
	})
}

type interleavedHistory struct {
	store.HistoryStore
	afterRead func()
}

func (h interleavedHistory) ListSince(ctx context.Context, since time.Time) ([]store.HistoryRow, error) {
	rows, err := h.HistoryStore.ListSince(ctx, since)
	if err == nil {
		h.afterRead()
	}
	return rows, err
}

func (h interleavedHistory) Update(ctx context.Context, merge func([]store.HistoryRow) ([]store.HistoryRow, error)) error {
	return h.HistoryStore.Update(ctx, func(rows []store.HistoryRow) ([]store.HistoryRow, error) {
		h.afterRead()
		return merge(rows)
	})
}

func TestMergeWordbankPreservesInterleavedTombstone(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "destination.db")
	dst, err := store.OpenSQLiteWordbank(path)
	require.NoError(t, err)
	defer dst.Close()
	other, err := store.OpenSQLiteWordbank(path)
	require.NoError(t, err)
	defer other.Close()
	_, err = other.DB().Exec("PRAGMA busy_timeout=0")
	require.NoError(t, err)

	old := openTempWordbank(t, "old.db")
	newer := openTempWordbank(t, "newer.db")
	row := store.WordbankRow{Word: "apple", CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"}
	require.NoError(t, old.Upsert(ctx, row))
	row.UpdateTime = "2024-12-01T00:00:00Z"
	row.DeletedAt = row.UpdateTime
	require.NoError(t, newer.Upsert(ctx, row))

	var competingErr error
	gated := interleavedWordbank{WordbankStore: dst, afterRead: func() {
		_, competingErr = MergeWordbank(ctx, other, newer)
	}}
	_, err = MergeWordbank(ctx, gated, old)
	require.NoError(t, err)
	if competingErr != nil {
		require.ErrorIs(t, competingErr, sqlite3.BUSY)
		_, err = MergeWordbank(ctx, other, newer)
		require.NoError(t, err)
	}

	rows, err := dst.ListSince(ctx, time.Time{})
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, row.UpdateTime, rows[0].UpdateTime)
	require.Equal(t, row.DeletedAt, rows[0].DeletedAt, "older merge must not resurrect the newer tombstone")
}

func TestMergeHistoryPreservesInterleavedAppend(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "destination.db")
	dst, err := store.OpenSQLiteHistory(path)
	require.NoError(t, err)
	defer dst.Close()
	other, err := store.OpenSQLiteHistory(path)
	require.NoError(t, err)
	defer other.Close()
	_, err = other.DB().Exec("PRAGMA busy_timeout=0")
	require.NoError(t, err)

	src := openTempHistory(t, "source.db")
	row := store.HistoryRow{Word: "doctor", Count: 5, CreateTime: "2024-01-01T00:00:00Z", UpdateTime: "2024-06-01T00:00:00Z"}
	require.NoError(t, dst.Upsert(ctx, row))
	row.UpdateTime = "2024-12-01T00:00:00Z"
	require.NoError(t, src.Upsert(ctx, row))

	var competingErr error
	gated := interleavedHistory{HistoryStore: dst, afterRead: func() {
		competingErr = other.Append(ctx, "doctor")
	}}
	_, err = MergeHistory(ctx, gated, src)
	require.NoError(t, err)
	if competingErr != nil {
		require.ErrorIs(t, competingErr, sqlite3.BUSY)
		require.NoError(t, other.Append(ctx, "doctor"))
	}

	rows, err := dst.List(ctx)
	require.NoError(t, err)
	require.Len(t, rows, 1)
	require.Equal(t, 6, rows[0].Count, "merge must not discard the local query increment")
	require.True(t, parseTimeStr(rows[0].UpdateTime).After(parseTimeStr(row.UpdateTime)))
}
