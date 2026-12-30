// SPDX-License-Identifier: MIT

package sanitizers

import "testing"

func TestIssue1P2NL(t *testing.T) {
	cases := []struct {
		name  string
		input string
		want  string
	}{
		{
			name:  "issue_title_greater_than",
			input: `<p title="3 > 2">正文</p>`,
			want:  "正文\n",
		},
		{
			name:  "single_quoted_attribute",
			input: `<p title='3 > 2'>正文</p>`,
			want:  "正文\n",
		},
		{
			name:  "issue_custom_tag",
			input: `<p-card>卡片</p-card>`,
			want:  `<p-card>卡片</p-card>`,
		},
		{
			name:  "custom_tag_preserves_case_and_attributes",
			input: `<P-Custom CLASS="x">内容</P-Custom>`,
			want:  `<P-Custom CLASS="x">内容</P-Custom>`,
		},
		{
			name:  "other_p_prefixed_tags",
			input: `<pre>文本</pre><picture>图片</picture>`,
			want:  `<pre>文本</pre><picture>图片</picture>`,
		},
		{
			name:  "multiple_paragraphs",
			input: `<p>hello</p><p>world</p>`,
			want:  "hello\nworld\n",
		},
		{
			name:  "mixed_case_paragraphs",
			input: `<P>hello</p><p>world</P>`,
			want:  "hello\nworld\n",
		},
		{
			name:  "empty_attribute",
			input: `<p title="">正文</p>`,
			want:  "正文\n",
		},
		{
			name:  "multiple_quoted_greater_than_attributes",
			input: `<p data-x="1 > 0" title="2 > 1">内容</p>`,
			want:  "内容\n",
		},
		{
			name:  "greater_than_in_text",
			input: `<p>3 > 2</p>outside > text`,
			want:  "3 > 2\noutside > text",
		},
		{
			name:  "self_closing_paragraph",
			input: `before<p/>after`,
			want:  `beforeafter`,
		},
		{
			name:  "comment_preserved",
			input: `<!-- <p title="3 > 2">注释</p> --><p>正文</p>`,
			want:  "<!-- <p title=\"3 > 2\">注释</p> -->正文\n",
		},
		{
			name:  "other_tag_attribute_preserved",
			input: `<SPAN data-x="<p>保留</p>">文本</SPAN>`,
			want:  `<SPAN data-x="<p>保留</p>">文本</SPAN>`,
		},
		{
			name:  "script_text_preserved",
			input: `<script>const s = "<p>text</p>";</script><p>正文</p>`,
			want:  "<script>const s = \"<p>text</p>\";</script>正文\n",
		},
		{
			name:  "entities_preserved",
			input: `<p>&lt;p&gt; &amp;</p>`,
			want:  "&lt;p&gt; &amp;\n",
		},
		{
			name:  "incomplete_tag_preserved",
			input: `before<p`,
			want:  `before<p`,
		},
		{
			name:  "plain_text",
			input: `正文 > text`,
			want:  `正文 > text`,
		},
		{
			name: "empty_input",
		},
	}

	for _, tt := range cases {
		t.Run(tt.name, func(t *testing.T) {
			got := tt.input
			P2NL(&got)
			if got != tt.want {
				t.Fatalf("input: %q\ngot:   %q\nwant:  %q", tt.input, got, tt.want)
			}
		})
	}
}
