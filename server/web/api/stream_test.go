package api

import (
	"testing"

	"server/torr/state"
)

func TestUnescapeQuery(t *testing.T) {
	for _, tc := range []struct{ in, want string }{
		{"Plain Title", "Plain Title"},
		{"Caf%C3%A9", "Café"},
		{"100% Pure", "100% Pure"},
		{"50%", "50%"},
		{"%zz", "%zz"},
		{"", ""},
	} {
		if got := unescapeQuery(tc.in); got != tc.want {
			t.Errorf("unescapeQuery(%q) = %q, want %q", tc.in, got, tc.want)
		}
	}
}

func TestResolveFileIndexFromStatus(t *testing.T) {
	singleVideoWithExtras := &state.TorrentStatus{
		FileStats: []*state.TorrentFileStat{
			{Id: 1, Path: "Movie (2026)/Movie (2026).mkv", Length: 7_000_000_000},
			{Id: 2, Path: "Movie (2026)/Telegram.url", Length: 124},
			{Id: 3, Path: "Movie (2026)/WolfTorrent.url", Length: 120},
		},
	}
	if got := resolveFileIndexFromStatus(singleVideoWithExtras, "", 3, "", ""); got != 1 {
		t.Errorf("single playable file with .url extras: got %d, want 1", got)
	}
	if got := resolveFileIndexFromStatus(singleVideoWithExtras, "", 3, "2", ""); got != 2 {
		t.Errorf("explicit index must win: got %d, want 2", got)
	}

	multiVideo := &state.TorrentStatus{
		FileStats: []*state.TorrentFileStat{
			{Id: 101, Path: "Show/S01E01.mkv", Length: 1_000_000_000},
			{Id: 102, Path: "Show/S01E02.mkv", Length: 1_000_000_000},
			{Id: 2, Path: "Show/Site.url", Length: 100},
		},
	}
	if got := resolveFileIndexFromStatus(multiVideo, "", 3, "", ""); got != -1 {
		t.Errorf("multi-episode torrent without index: got %d, want -1", got)
	}
}
