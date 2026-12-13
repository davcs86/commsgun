import { describe, expect, it } from 'vitest';
import { textOf, withoutComments } from './html.js';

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
});
