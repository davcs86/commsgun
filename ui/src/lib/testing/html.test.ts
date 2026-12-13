import { describe, expect, it } from 'vitest';
import { elements, textOf, withoutComments } from './html.js';

describe('withoutComments', () => {
	it('removes every comment, including nested-looking and multi-line ones', () => {
		expect(withoutComments('a<!---->b<!--[-->c<!--]-->d')).toBe('abcd');
		expect(withoutComments('a<!--\nx\n-->b')).toBe('ab');
		expect(withoutComments('a<!--<!---->-->b')).toBe('a-->b');
		expect(withoutComments('a<!-- unclosed')).toBe('a');
	});
});

describe('textOf', () => {
	it('is the text with tags as spaces and whitespace collapsed', () => {
		expect(textOf('<p>App <!---->ops<!----> is\n\t<b>off</b>.</p>')).toBe('App ops is off .');
	});

	it('reads past a > inside a quoted attribute value', () => {
		expect(textOf(`<div class="has-[>svg]:gap-2" title='a>b'>Down</div>`)).toBe('Down');
	});
});

describe('elements', () => {
	it("reads each element's attributes, quoted, unquoted or bare, and skips longer tag names", () => {
		const markup = `<input type="hidden" name='range' value=1h><inputs x="1"><!-- <input name="no"> --><input disabled name="a>b" />`;
		expect(elements(markup, 'input')).toEqual([
			{ type: 'hidden', name: 'range', value: '1h' },
			{ disabled: '', name: 'a>b' }
		]);
	});
});
