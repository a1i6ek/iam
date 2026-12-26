// Stylelint for this app (make lint). Colours,
// spacing, radii, font sizes and weights, line heights and shadows come from
// the theme's tokens: a raw value of any of them is refused outside the files
// that define the tokens. A fixed dimension (an icon box, a border's width) may
// still be written as it is.
const tokensOnly = {
	'color-no-hex': true,
	'color-named': 'never',
	'function-disallowed-list': ['rgb', 'rgba', 'hsl', 'hsla', 'hwb', 'lab', 'lch', 'oklab', 'oklch'],
	'declaration-property-unit-disallowed-list': {
		'/^(padding|margin|gap|row-gap|column-gap|inset)/': ['px'],
		'/^border(-[a-z]+)*-radius$/': ['px'],
		'font-size': ['px'],
		'line-height': ['px'],
		'box-shadow': ['px']
	},
	'declaration-property-value-allowed-list': {
		'font-weight': ['/^var\\(--font-weight-[a-z]+\\)$/', 'inherit']
	}
};

/** @type {import('stylelint').Config} */
export default {
	extends: ['stylelint-config-standard'],
	rules: {
		...tokensOnly,
		// Vite inlines @import only in its bare-string form.
		'import-notation': null,
		// Svelte's own: a selector that reaches past the component.
		'selector-pseudo-class-no-unknown': [true, { ignorePseudoClasses: ['global'] }],
		// Media queries keep the min-/max-width the code is written in.
		'media-feature-range-notation': 'prefix',
		// Kebab case, and the flow editor library's own svelte-flow__ names.
		'selector-class-pattern': [
			'^([a-z][a-z0-9]*)(-[a-z0-9]+)*$|^svelte-flow__[a-z-]+$',
			{ message: 'Expected a kebab-case class' }
		],
		// Each component's styles are scoped to it, so the order of two of its
		// selectors rarely decides which wins across components, which is what
		// this rule guards; it misfires on nearly every component.
		'no-descending-specificity': null,
		// Tailwind's own at-rules, in tailwind.css.
		'at-rule-no-unknown': [
			true,
			{
				ignoreAtRules: [
					'theme',
					'custom-variant',
					'slot',
					'apply',
					'source',
					'utility',
					'variant',
					'reference'
				]
			}
		]
	},
	overrides: [
		{ files: ['**/*.svelte'], customSyntax: 'postcss-html' },
		{
			// Where the tokens are made: shadcn's theme, the panel's names for
			// it, and the faces shipped, each declaring its own weight.
			files: [
				'src/lib/styles/tailwind.css',
				'src/lib/styles/themes.css',
				'src/lib/styles/fonts.css'
			],
			rules: {
				...Object.fromEntries(Object.keys(tokensOnly).map((rule) => [rule, null])),
				'value-keyword-case': null,
				// shadcn's theme, as it publishes it.
				'lightness-notation': null,
				'hue-degree-notation': null,
				'font-family-name-quotes': null,
				'color-hex-length': null,
				'custom-property-empty-line-before': null
			}
		}
	],
	// shadcn's components are added by its CLI, styled with Tailwind's classes.
	ignoreFiles: [
		'src/lib/components/shadcn/**',
		'**/node_modules/**',
		'**/build/**',
		'**/.svelte-kit/**'
	]
};
