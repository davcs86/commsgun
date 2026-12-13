import { readFileSync } from 'node:fs';
import { createRequire } from 'node:module';
import { contrastRatio, type Srgb } from '@hom3lab/tenant-kit-ui/palette';
import { describe, expect, it } from 'vitest';
import { OUTCOMES } from './outcomes.js';

const css = readFileSync(new URL('../routes/layout.css', import.meta.url), 'utf8');
const kit = readFileSync(
	createRequire(import.meta.url).resolve('@hom3lab/tenant-kit-ui/tokens.css'),
	'utf8'
);

// A block's declarations: the text from its selector to its closing brace.
const block = (source: string, selector: string) => {
	const at = source.indexOf(selector);
	if (at < 0) throw new Error(`${selector} not found`);
	return source.slice(at, source.indexOf('}', at));
};

const DARK = [
	":root[data-theme='dark']",
	":root[data-resolved='dark']",
	":root:not([data-theme='light'])"
];

function oklch(source: string, name: string): [number, number, number] {
	const m = source.match(new RegExp(`--${name}:\\s*oklch\\(([\\d.]+) ([\\d.]+) ([\\d.]+)\\)`));
	if (!m) throw new Error(`--${name} not found`);
	return [Number(m[1]), Number(m[2]), Number(m[3])];
}

// OKLCH to gamma-encoded sRGB, clipped to the gamut.
function srgb([L, C, h]: [number, number, number]): Srgb {
	const a = C * Math.cos((h * Math.PI) / 180);
	const b = C * Math.sin((h * Math.PI) / 180);
	const l = (L + 0.3963377774 * a + 0.2158037573 * b) ** 3;
	const m = (L - 0.1055613458 * a - 0.0638541728 * b) ** 3;
	const s = (L - 0.0894841775 * a - 1.291485548 * b) ** 3;
	const enc = (v: number) => {
		const c = Math.min(1, Math.max(0, v));
		return c <= 0.0031308 ? 12.92 * c : 1.055 * c ** (1 / 2.4) - 0.055;
	};
	return [
		enc(4.0767416621 * l - 3.3077115913 * m + 0.2309699292 * s),
		enc(-1.2684380046 * l + 2.6097574011 * m - 0.3413193965 * s),
		enc(-0.0041960863 * l - 0.7034186147 * m + 1.707614701 * s)
	];
}

const SCHEMES = {
	light: { tenant: block(css, ':root {'), kit: block(kit, ':root {') },
	dark: { tenant: block(css, DARK[0]), kit: block(kit, DARK[0]) }
};

describe.each(Object.entries(SCHEMES))('outcome colours, %s scheme', (_, { tenant, kit }) => {
	const card = srgb(oklch(kit, 'card'));
	const colour = (o: string) => srgb(oklch(tenant, `outcome-${o}`));

	it.each(OUTCOMES)('%s has at least 3:1 against the card', (o) => {
		expect(contrastRatio(colour(o), card)).toBeGreaterThanOrEqual(3);
	});

	it('neighbouring stacked outcomes differ in lightness, not only in hue', () => {
		for (let i = 1; i < OUTCOMES.length; i++) {
			expect(contrastRatio(colour(OUTCOMES[i]), colour(OUTCOMES[i - 1]))).toBeGreaterThanOrEqual(
				1.2
			);
		}
	});
});

it('the three dark blocks give the same outcome colours', () => {
	const [first, ...rest] = DARK.map((s) =>
		OUTCOMES.map((o) => oklch(block(css, s), `outcome-${o}`))
	);
	for (const other of rest) expect(other).toEqual(first);
});
