// Test helpers over server-rendered markup, for comparing what a page says. They scan the markup instead of matching
// it with regular expressions; nothing here sanitizes HTML for display.

/** markup without its comments, such as Svelte's hydration markers (<!---->, <!--[-->, <!--]-->). */
export function withoutComments(markup: string): string {
	let out = '';
	let at = 0;
	for (;;) {
		const open = markup.indexOf('<!--', at);
		if (open < 0) return out + markup.slice(at);
		out += markup.slice(at, open);
		const close = markup.indexOf('-->', open + 4);
		if (close < 0) return out;
		at = close + 3;
	}
}

/** The text of markup: comments and tags removed, each tag counted as a space, runs of whitespace as one space. */
export function textOf(markup: string): string {
	const html = withoutComments(markup);
	let out = '';
	let inTag = false;
	for (const c of html) {
		if (inTag) {
			if (c === '>') {
				inTag = false;
				out += ' ';
			}
		} else if (c === '<') {
			inTag = true;
		} else {
			out += c;
		}
	}
	return out.split(/\s+/).join(' ').trim();
}
