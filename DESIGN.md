---
name: Vibe Cooking
description: A warm editorial recipe ledger built for finding and cooking household favorites again.
colors:
  cookbook-stock: "#f4efe5"
  binding-cloth: "#e8dfcf"
  printers-ink: "#211e19"
  pencil-note: "#6d665c"
  binding-rule: "#cbc0af"
  tomato-paste: "#b83b27"
  tomato-reduction: "#7f291d"
  herb-stem: "#405c45"
  recipe-cream: "#fffaf0"
typography:
  display:
    fontFamily: "Georgia, 'Times New Roman', serif"
    fontSize: "clamp(3.2rem, 9vw, 7.5rem)"
    fontWeight: 400
    lineHeight: 0.9
    letterSpacing: "-0.055em"
  headline:
    fontFamily: "'Helvetica Neue', Helvetica, Arial, sans-serif"
    fontSize: "clamp(2.75rem, 5vw, 4.75rem)"
    fontWeight: 600
    lineHeight: 0.98
    letterSpacing: "-0.05em"
  title:
    fontFamily: "Georgia, 'Times New Roman', serif"
    fontSize: "clamp(1.5rem, 3vw, 2.2rem)"
    fontWeight: 400
    lineHeight: 1.05
  body:
    fontFamily: "'Helvetica Neue', Helvetica, Arial, sans-serif"
    fontSize: "1rem"
    fontWeight: 400
    lineHeight: 1.5
  reading:
    fontFamily: "Georgia, 'Times New Roman', serif"
    fontSize: "1.15rem"
    fontWeight: 400
    lineHeight: 1.65
  label:
    fontFamily: "'Helvetica Neue', Helvetica, Arial, sans-serif"
    fontSize: "0.75rem"
    fontWeight: 700
    lineHeight: 1.2
    letterSpacing: "0.08em"
rounded:
  none: "0"
  round: "50%"
spacing:
  "2xs": "0.25rem"
  xs: "0.5rem"
  sm: "0.75rem"
  md: "1rem"
  lg: "1.5rem"
  xl: "2rem"
  "2xl": "3rem"
components:
  text-button:
    backgroundColor: "transparent"
    textColor: "{colors.printers-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.none}"
    padding: "0"
  filter-chip:
    backgroundColor: "transparent"
    textColor: "{colors.pencil-note}"
    rounded: "{rounded.none}"
    padding: "0.55rem 0.8rem"
  filter-chip-selected:
    backgroundColor: "transparent"
    textColor: "{colors.printers-ink}"
    rounded: "{rounded.none}"
    padding: "0.55rem 0.8rem"
  search-field:
    backgroundColor: "transparent"
    textColor: "{colors.printers-ink}"
    typography: "{typography.body}"
    rounded: "{rounded.none}"
    padding: "0.8rem 0"
  tag:
    backgroundColor: "transparent"
    textColor: "{colors.pencil-note}"
    typography: "{typography.label}"
    rounded: "{rounded.none}"
    padding: "0.25rem 0.5rem"
  rating-badge:
    backgroundColor: "{colors.recipe-cream}"
    textColor: "{colors.printers-ink}"
    typography: "{typography.label}"
    rounded: "{rounded.none}"
    padding: "0.45rem 0.65rem"
---

# Design System: Vibe Cooking

## Overview

**Creative North Star: "The Cook's Ledger"**

Vibe Cooking feels like a well-used household record book interpreted with editorial discipline. Warm paper surfaces, emphatic food imagery, oversized serif moments, and compact annotations make the collection personal without becoming rustic decoration. The system is warm, editorial, and practical: cultivated enough to reward browsing, direct enough to cook from.

The interface avoids the generic recipe-platform look of glossy marketplace cards, rounded app chrome, promotional badges, and conversion-driven food-blog conventions. It favors print-like hierarchy and visible structure over ornamental UI. Components are tactile and matter-of-fact, while typography and changing recipe imagery provide expression.

**Key Characteristics:**
- Warm paper-toned canvas with sparse produce-derived accents.
- Editorial serif display type paired with sans-serif controls and metadata.
- Equal image-led recipe grids with centered incomplete rows and direct mobile reading order.
- Square controls, fine rules, circular status marks, and almost no visual effects.
- Complete, legible states for bilingual browsing and practical cooking reference.

## Colors

The palette resembles cookbook stock marked with dark ink, tomato paste, and herb stems; color stays material and culinary rather than digital or decorative.

### Primary
- **Tomato Paste** (`tomato-paste`): The principal accent for focus outlines, disliked states, note rules, and moments that require immediate attention.
- **Tomato Reduction** (`tomato-reduction`): The deeper editorial accent for eyebrows, numbered methods, hover emphasis, and compact hierarchy.

### Secondary
- **Herb Stem** (`herb-stem`): A reserved positive-state color used for liked verdicts rather than broad decoration.

### Neutral
- **Cookbook Stock** (`cookbook-stock`): The uninterrupted page background and dominant visual field.
- **Binding Cloth** (`binding-cloth`): Recessed image placeholders, note panels, skeletons, and the darker paper layer.
- **Printer's Ink** (`printers-ink`): Primary text, strong rules, and selected control states.
- **Pencil Note** (`pencil-note`): Secondary copy, metadata, quiet controls, and supporting labels.
- **Binding Rule** (`binding-rule`): Fine dividers, field borders, and structural outlines.
- **Recipe Cream** (`recipe-cream`): A clean inset surface for badges, selects, and loading highlights.

### Named Rules

**The Ink-and-Produce Rule.** Neutrals carry the interface; tomato and herb colors communicate emphasis or verdict, never broad ambient decoration.

**The One Accent at a Time Rule.** A component uses tomato, herb, or plain ink as its active voice, never a mixture of competing accents.

## Typography

**Display Font:** Georgia (with Times New Roman and system serif fallbacks)  
**Body Font:** Helvetica Neue (with Helvetica, Arial, and sans-serif fallbacks)

**Character:** Georgia gives titles, quantities, initials, and long-form method text the familiarity of a personal cookbook. Helvetica Neue keeps navigation, metadata, filters, and facts compact, contemporary, and operational.

### Hierarchy
- **Display** (regular, fluid `display`, 0.9 line-height): Oversized shelf and state headlines, usually constrained to approximately 12 characters per line.
- **Headline** (semibold, fluid `headline`, 0.98 line-height): Recipe-detail titles where fast identification outranks literary character.
- **Title** (regular, fluid `title`, 1.05 line-height): Recipe-card names and mid-level editorial headings.
- **Body** (regular, `body`, 1.5 line-height): Interface copy, summaries, controls, and general-purpose reading.
- **Reading** (regular, `reading`, 1.65 line-height): Cooking methods and other sustained instructional prose.
- **Label** (bold, `label`, 0.08em tracking): Uppercase metadata, field labels, counts, navigation, and compact status language.

### Named Rules

**The Serif for Memory Rule.** Use serif type for recipe identity, quantities, reflective notes, and authored cooking content; use sans-serif type for direction, status, controls, and system facts.

**The Tight Display Rule.** Large headings use compressed tracking and compact line-height; do not add airy leading to editorial display type.

## Layout

The primary frame is a centered container capped at 78rem with 1rem minimum side gutters. Shelf pages begin with a large editorial introduction, then a rule-bound tool row, then an equal-width recipe grid. The shelf uses three columns on wide screens, two at intermediate widths, and one on mobile; incomplete final rows stay centered so peer recipes never appear unequally important.

Recipe detail shifts from browsing to reference: a balanced two-column hero pairs facts with a 4:3 image, nutrition forms a horizontal data band, and the main content uses a narrower ingredient column beside a wider method column. Vertical section spacing is deliberately generous, generally between 3rem and 8rem, while control spacing stays compact on the 0.25rem to 2rem rhythm.

At 54rem, tools stack, cards become two-up, and all detail-page columns collapse to one. At 40rem, the shelf becomes a single reading stream, filter chips wrap onto additional lines for longer labels, supplementary counts disappear, facts and metadata wrap, and notes bleed to the viewport gutter. Responsive changes simplify topology rather than miniaturizing desktop compositions.

## Elevation & Depth

The system uses print-like layering and no box shadows. Depth comes from adjacent paper tones, fine rules, image cropping, typographic scale, and occasional edge-to-edge inset panels. Hover feedback is expressed through underlines, color shifts, or a restrained image scale rather than lifted cards.

### Named Rules

**The Paper Stack Rule.** Create hierarchy with Cookbook Stock, Binding Cloth, Recipe Cream, borders, and spacing; do not simulate floating sheets with shadows.

**The Flat at Rest Rule.** Every surface remains physically flat at rest, and interaction feedback must not introduce elevation.

## Shapes

The form language contrasts straight-edged printed matter with small circular marks. Fields, chips, cards, image frames, panels, and buttons use square corners. Circles are reserved for the VC brand stamp, verdict dots, and other compact symbolic indicators. Fine one-pixel rules provide most containment; image frames clip content without rounding.

**The Square-and-Circle Rule.** Rectangles organize content; circles identify or signal. Do not soften general UI with intermediate rounded rectangles.

## Components

Components are tactile and matter-of-fact: they show their structure clearly, use minimal ornament, and respond with ink, rules, or restrained motion.

### Buttons
- **Shape:** Square and unfilled, usually expressed as text with a one-pixel underline or as a compact outlined control. Interactive targets maintain a 2.75rem minimum height.
- **Primary:** The system has no filled call-to-action button; importance comes from position, weight, and a visible rule.
- **Hover / Focus:** Hover may shift text to Tomato Reduction. Keyboard focus uses a three-pixel Tomato Paste outline with a three-pixel offset.
- **Disabled:** Muted to Pencil Note at half opacity, with no active underline and a default cursor.

### Chips
- **Filter style:** Unselected filters are borderless Pencil Note text. The selected filter gains a one-pixel Printer's Ink outline and matching text.
- **Tag style:** Tags always retain a one-pixel Binding Rule outline, compact uppercase type, and no fill.
- **State:** Chips never become pills; selection is communicated through rules and ink.

### Cards / Containers
- **Corner Style:** Square, with images clipped to a 4:3 rectangle.
- **Background:** Cards remain on Cookbook Stock without a separate panel fill.
- **Shadow Strategy:** None; image area, spacing, and typography establish the card boundary.
- **Border:** No outer border. Internal tag borders and metadata rhythm provide structure.
- **Internal Padding:** A 1rem gap separates image and body; text remains aligned to the image edge.
- **Behavior:** Food photography scales to 102.5% over 300ms on hover. Missing images become ruled Binding Cloth editorial plates with an oversized italic initial, compact VC and locale marks, and the same 4:3 crop as photography.

### Inputs / Fields
- **Search:** Transparent, square, and defined only by a two-pixel Printer's Ink baseline.
- **Select:** Recipe Cream fill with a one-pixel Binding Rule outline and square corners.
- **Focus:** Search combines a Tomato Reduction baseline with the global three-pixel Tomato Paste outline; other fields retain the same visible focus ring.

### Navigation

The header and footer share the centered content frame and are separated from content by one-pixel Binding Rules. The brand combines a circular serif VC stamp with a serif wordmark. Language navigation is compact uppercase sans-serif text; the current language gains an ink underline. Mobile preserves this identity rather than replacing it with a menu.

### Rating Badge

The verdict badge pairs a small circular dot with uppercase status text. Liked uses a filled Herb Stem dot, disliked uses Tomato Paste, neutral remains outlined, and unrated becomes dashed. Over photography, the badge sits on a square Recipe Cream patch for reliable contrast.

### Serving Scaler

The scaler is a compact three-cell outlined control. Minus and plus remain borderless; the serif quantity sits between two vertical Binding Rules. It behaves like a small piece of typesetting machinery rather than a rounded stepper widget.

## Do's and Don'ts

### Do:
- **Do** let food imagery, recipe titles, and cooking history carry the emotional weight.
- **Do** preserve the serif-for-memory and sans-for-direction division.
- **Do** build hierarchy with paper tones, one-pixel rules, scale, and generous section spacing.
- **Do** keep active states explicit through ink, tomato, herb, underlines, or outlines.
- **Do** collapse layouts into direct reading order on small screens instead of shrinking desktop grids.

### Don't:
- **Don't** introduce glossy marketplace cards, promotional ribbons, or conversion-oriented food-blog decoration.
- **Don't** use rounded rectangles, pill controls, gradients, glows, glass effects, or drop shadows.
- **Don't** spread accent colors across large passive surfaces or combine tomato and herb accents decoratively.
- **Don't** replace the expressive serif and utilitarian sans pairing with a single undifferentiated type voice.
- **Don't** place recipe cards inside extra containers; the image and typography already define the unit.
