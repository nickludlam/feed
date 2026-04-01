package fetch

import (
	"os"
	"testing"

	"github.com/mmcdole/gofeed"
)

func TestParseAtomFeedFile(t *testing.T) {
	// The path is relative to the directory of this test file.
	filePath := "testdata/atom_feed.xml"
	file, err := os.Open(filePath)
	if err != nil {
		t.Fatalf("failed to open feed file %s: %v", filePath, err)
	}
	defer file.Close()

	parser := gofeed.NewParser()
	feed, err := parser.Parse(file)
	if err != nil {
		t.Fatalf("failed to parse feed: %v", err)
	}

	// 1. Metadata subtest
	t.Run("Metadata", func(t *testing.T) {
		expectedFeedTitle := "Anil Madhavapeddy's feed"
		if feed.Title != expectedFeedTitle {
			t.Errorf("expected feed title %q, got %q", expectedFeedTitle, feed.Title)
		}

		expectedFeedAuthor := "Anil Madhavapeddy"
		if feed.Author == nil || feed.Author.Name != expectedFeedAuthor {
			gotAuthor := "nil"
			if feed.Author != nil {
				gotAuthor = feed.Author.Name
			}
			t.Errorf("expected feed author %q, got %q", expectedFeedAuthor, gotAuthor)
		}

		// Check number of entries (gofeed reports 366)
		expectedEntryCount := 366
		if len(feed.Items) != expectedEntryCount {
			t.Errorf("expected %d entries, got %d", expectedEntryCount, len(feed.Items))
		}
	})

	// 2. Table-driven entry verification
	t.Run("Entries", func(t *testing.T) {
		entryCases := []struct {
			index       int
			targetTitle string
			targetURL   string
		}{
			{
				index:       0,
				targetTitle: ".plan-26-13: Oxidised, standardised, and syndicated",
				targetURL:   "https://anil.recoil.org/notes/2026w13",
			},
			{
				index:       1,
				targetTitle: "TESSERA now supports the Zarr geo-embeddings convention proposal",
				targetURL:   "https://anil.recoil.org/notes/tessera-embeddings-convention",
			},
		}

		for _, tc := range entryCases {
			t.Run(tc.targetTitle, func(t *testing.T) {
				if tc.index >= len(feed.Items) {
					t.Fatalf("index %d out of bounds (len=%d)", tc.index, len(feed.Items))
				}

				item := feed.Items[tc.index]

				// Verify Title
				if item.Title != tc.targetTitle {
					t.Errorf("expected title %q, got %q", tc.targetTitle, item.Title)
				}

				// Verify URL presence in Links
				found := false
				for _, l := range item.Links {
					if l == tc.targetURL {
						found = true
						break
					}
				}
				if !found {
					t.Errorf("expected URL %q not found in item links %v", tc.targetURL, item.Links)
				}

				// Basic integrity checks
				if item.Published == "" {
					t.Error("expected published date to be populated")
				}
				if item.Content == "" {
					t.Error("expected content to be populated")
				}
			})
		}
	})
}
