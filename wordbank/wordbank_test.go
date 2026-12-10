package wordbank

import (
	"context"
	"errors"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/ChaosNyaruko/ondict/store"
)

func TestWordBankAddListContainsAndRemove(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	require.NoError(t, Add(" apple "))
	require.NoError(t, Add("banana"))

	contains, err := Contains("apple")
	require.NoError(t, err)
	require.True(t, contains)

	words, err := List()
	require.NoError(t, err)
	require.Len(t, words, 2)
	require.ElementsMatch(t, []string{"apple", "banana"}, []string{words[0].Name, words[1].Name})
	require.NotEmpty(t, words[0].CreateTime)
	require.NotEmpty(t, words[0].UpdateTime)

	require.NoError(t, Remove("apple"))
	contains, err = Contains("apple")
	require.NoError(t, err)
	require.False(t, contains)
}

func TestWordBankAddIsCaseInsensitive(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	require.NoError(t, Add("Apple"))
	require.NoError(t, Add("apple"))

	words, err := List()
	require.NoError(t, err)
	require.Len(t, words, 1)
	require.Equal(t, "Apple", words[0].Name)
}

func TestWordBankRejectsEmptyWord(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	require.True(t, errors.Is(Add(" "), ErrEmptyWord))
	require.True(t, errors.Is(Remove(""), ErrEmptyWord))

	contains, err := Contains("")
	require.NoError(t, err)
	require.False(t, contains)
}

func TestWordBankRemoveLeavesTombstone(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	require.NoError(t, Add("apple"))
	require.NoError(t, Remove("apple"))

	// List() hides tombstones.
	live, err := List()
	require.NoError(t, err)
	require.Empty(t, live)

	contains, err := Contains("apple")
	require.NoError(t, err)
	require.False(t, contains)

	// ListWithDeleted exposes the tombstone for sync/merge.
	all, err := ListWithDeleted()
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Equal(t, "apple", all[0].Name)
	require.NotEmpty(t, all[0].DeletedAt, "expected deleted_at to be set")
}

func TestWordBankReAddClearsTombstone(t *testing.T) {
	t.Setenv("HOME", t.TempDir())

	require.NoError(t, Add("apple"))
	require.NoError(t, Remove("apple"))
	require.NoError(t, Add("apple"))

	contains, err := Contains("apple")
	require.NoError(t, err)
	require.True(t, contains)

	all, err := ListWithDeleted()
	require.NoError(t, err)
	require.Len(t, all, 1)
	require.Empty(t, all[0].DeletedAt, "re-add must clear the tombstone")
}

// An injected database must remain installed rather than being replaced by
// the default HOME-based store on the next operation.
func TestSetStoreKeepsInjectedDatabase(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	injected, err := store.OpenSQLiteWordbank(filepath.Join(t.TempDir(), "injected.db"))
	require.NoError(t, err)
	SetStore(injected)
	t.Cleanup(func() {
		SetStore(nil)
		_ = injected.Close()
	})

	require.NoError(t, Add("hello"))
	found, err := injected.Contains(context.Background(), "hello")
	require.NoError(t, err)
	require.True(t, found)

	require.NoError(t, Remove("hello"))
	found, err = injected.Contains(context.Background(), "hello")
	require.NoError(t, err)
	require.False(t, found)
}

func TestList_WithItems(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	SetStore(nil)

	require.NoError(t, Add("mango"))
	require.NoError(t, Add("papaya"))

	words, err := List()
	require.NoError(t, err)
	names := make([]string, 0, len(words))
	for _, w := range words {
		names = append(names, w.Name)
	}
	require.Contains(t, names, "mango")
	require.Contains(t, names, "papaya")
}

func TestListWithDeleted_AfterRemove(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	SetStore(nil)

	require.NoError(t, Add("lychee"))
	require.NoError(t, Remove("lychee"))

	// ListWithDeleted should include tombstoned words.
	words, err := ListWithDeleted()
	require.NoError(t, err)
	found := false
	for _, w := range words {
		if w.Name == "lychee" {
			found = true
			require.NotEmpty(t, w.DeletedAt, "removed word should have DeletedAt set")
		}
	}
	require.True(t, found, "tombstoned word should appear in ListWithDeleted")
}

func TestContains_True(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	SetStore(nil)

	require.NoError(t, Add("guava"))
	ok, err := Contains("guava")
	require.NoError(t, err)
	require.True(t, ok)
}

func TestContains_False(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	SetStore(nil)

	ok, err := Contains("no_such_word_xyz")
	require.NoError(t, err)
	require.False(t, ok)
}
