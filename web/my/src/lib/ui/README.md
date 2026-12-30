# The design system

The components, colours and type of all three apps, in plain Svelte 5 and
plain CSS. It has no dependencies but Svelte and the Remix Icon font: no
Tailwind, no component library. It looks as VK's VKUI does, whose sizes and
colours it was drawn after.

## Changing something

1. Edit it here, in `web/ui`.
2. Run `make ui`, which copies the folder into each app (`src/lib/ui`).
3. Look at http://localhost:5175/design under `make dev`: every component on
   one page. A build does not have that page.

Never edit an app's `src/lib/ui`: `make lint` fails when a copy differs. An
app keeps a whole copy because each is built from its own folder alone.

## What is where

| Path                  | What                                                        |
| --------------------- | ----------------------------------------------------------- |
| `styles/palette.css`  | Every colour, light and dark (`--vk-*`)                     |
| `styles/tokens.css`   | Names for them, and the sizes, spacing, radii, type, shadow |
| `styles/ground.css`   | What fills a control on the page, and on a card             |
| `styles/base.css`     | The bare page: reset, focus, scrollbars                     |
| `styles/controls.css` | What buttons and fields share                               |
| `components/`         | One file per component, its styles inside it                |
| `lib/`                | Small helpers: placing a popup, dates, toasts, labels       |
| `Gallery.svelte`      | Every component on one page                                 |
| `tests/`              | Run by each app's own `bun run test`                        |

- **Another brand colour:** `--vk-brand` and the `--vk-*` beside it in
  `palette.css`, in the light block and in both dark ones.
- **Rounder or squarer, denser or looser:** the radii and heights in
  `tokens.css`.
- **One component:** its own file; nothing else styles it.

## Using it

```svelte
<script lang="ts">
	import { Button, notify, TextField } from '#lib/ui/index.js';

	let name = $state('');
</script>

<TextField label="Name" bind:value={name} hint="Shown to everyone." />
<Button variant="solid" onclick={() => notify.success('Saved')}>Save</Button>
```

An app imports `src/lib/ui/styles/index.css` once, in its own stylesheet, and
puts one `<Toaster />` in its root layout. The few words the components say
themselves ("Close", "Copy") are English until the app gives its own with
`provideLabels`.

## What a control stands on

A card is white and the page is grey, so no one fill reads on both. Whatever is
a ground says so, and what stands on it is filled to match (`styles/ground.css`):

```svelte
<main data-ground="page">
	<SearchInput … />
	<!-- white, on the grey -->
	<div class="my-card" data-ground="card">
		<TextField … />
		<!-- grey, on the white -->
	</div>
</main>
```

`Panel`, `Card`, `FormSection`, `DataTable` and the dialogs already say it. A new
component takes `--fill-field`, `--fill-outline`, `--fill-chip` and the rest,
never the palette's own colours.

## How wide a form is

A field as wide as the window is hard to read and says nothing about what goes
in it. Three tokens in `styles/tokens.css` decide:

- `--form-max-width`: a page of settings. Put the whole page, header and tabs
  too, in a `PageContainer`, and its fields in `FormSection`s: what they are
  for on the left, the fields in a card on the right.
- `--field-max-width`: the most any field takes, wherever it stands.
- `--dialog-column-width`: the column of a full-screen dialog.

Short values go two to a line in a `FieldGrid`; an address or a token somebody
reads or copies has a line of its own. Tables take the whole page.

## Rules

- Files here import only each other, `svelte` and `$app/forms`; what knows
  about an app stays in the app (`components/common`).
- Colours, spacing, radii and type come from tokens; Stylelint refuses others.
- Text takes a role, `font: var(--font-body)`, never a size of its own.
- Callbacks are lower case, as the browser's: `onchange`, `onclose`.
- A new component is exported from `index.ts` and shown in `Gallery.svelte`.

## Taking it elsewhere

Copy this folder into a Svelte 5 project, install `remixicon` and import its
stylesheet and `styles/index.css`. Inter is each app's to ship; without it the
system's font is used. `BrandLogo` draws `lib/logo.ts`, this
company's: `make brand logo=…` writes it.

## Credit

Sizes, colours and behaviour follow [VKUI](https://vkui.io) (MIT, © VK).
The components are written here, not taken from its package.
