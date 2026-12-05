package domain

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestIconParams_TakesADrawingsNameOrOneEmoji(t *testing.T) {
	for _, choice := range []string{"", "book-open", "personal.icon_1", strings.Repeat("a", 100), "🎬", "👨‍👩‍👧‍👦", "🇵🇱", "👋🏽", "❤️", "1️⃣", "#️⃣", "🏴\U000e0067\U000e0062\U000e0065\U000e006e\U000e0067\U000e007f"} {
		t.Run(choice, func(t *testing.T) { assert.NoError(t, (IconParams{Icon: choice}).Validate()) })
	}
	for _, choice := range []string{".", "..", "../catalog", "a/b", `"><script>`, strings.Repeat("a", 101), "🎬🎬", "🎬 🎬", "🇵", "🇵🇱🇫🇷", "👋🏽🏽", "🏽", "🌲🏽", "🌲‍", "книга", "\xff", "\u200d", "❤️❤️", "1️⃣2️⃣", "\U000e0067"} {
		t.Run(choice, func(t *testing.T) { assert.Error(t, (IconParams{Icon: choice}).Validate()) })
	}
}
