package main

import "testing"

func TestNoteMarkdown_Elements(t *testing.T) {
	for _, tc := range []struct{ name, html, want string }{
		{"paragraph", "<p>Green</p><p>Blue</p>", "Green\n\nBlue"},
		{"h1", "<h1>One</h1>", "# One"}, {"h2", "<h2>Two</h2>", "## Two"}, {"h3", "<h3>Three</h3>", "### Three"},
		{"bold", "<strong>bold</strong>", "**bold**"}, {"italic", "<em>soft</em>", "*soft*"}, {"underline", "<u>line</u>", "line"},
		{"strike", "<s>cut</s>", "~~cut~~"}, {"inline code", "<code>x()</code>", "`x()`"},
		{"code block", "<pre><code>let x = 1</code></pre>", "```\nlet x = 1\n```"},
		{"link", "<a href='https://iris.example/'>iris</a>", "[iris](https://iris.example/)"},
		{"ordered", "<ol><li>a</li><li>b</li></ol>", "1. a\n2. b"}, {"unordered", "<ul><li>a</li><li>b</li></ul>", "- a\n- b"},
		{"nested", "<ul><li>a<ul><li>b</li></ul></li></ul>", "- a\n\n  - b"},
		{"quote", "<blockquote>root</blockquote>", "> root"},
		{"table", "<table><tr><th>Plant</th></tr><tr><td>Iris</td></tr></table>", "| Plant |\n|-------|\n| Iris  |"},
		{"image", "<img src='https://iris.example/i.png' alt='Bud'>", "![Bud](https://iris.example/i.png)"},
		{"break", "<p>A<br>B</p>", "A  \nB"}, {"empty", "", ""}, {"script", "<p>safe<script>hidden</script></p>", "safe"},
		{"style", "<style>hidden</style><u>safe</u>", "safe"}, {"trailing", "<p>word  </p>", "word"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := NoteMarkdown(tc.html)
			if err != nil || got != tc.want {
				t.Fatalf("got %q, want %q (%v)", got, tc.want, err)
			}
		})
	}
}
