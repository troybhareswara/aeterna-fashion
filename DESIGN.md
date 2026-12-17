---
version: "1.0"
name: "Saint Laurent (YSL.com) — Brutalist Parisian Editorial"
source: "https://www.ysl.com/en-us"
colors:
  canvas: "#FFFFFF"
  surface-product: "#F6F5F3"
  surface-glass: "rgba(255, 255, 255, 0.90)"
  surface-media-fallback: "#151B17"
  surface-disabled: "#E5E5E5"
  ink-primary: "#000000"
  ink-secondary: "#767676"
  ink-disabled: "#8C8C8C"
  ink-inverse: "#FFFFFF"
  border-strong: "#000000"
  border-muted: "#B0B0B0"
  grid-hairline: "#FFFFFF"
  scrim-dark: "rgba(0, 0, 0, 0.45)"
  scrim-light: "rgba(255, 255, 255, 0.55)"
  control-media-pill: "rgba(255, 255, 255, 0.35)"
typography:
  families:
    sans: "'HelveticaNeueLTStd', 'Helvetica_Reg', 'Helvetica Neue', Helvetica, Arial, sans-serif"
    serif-editorial: "'BemboStd', Georgia, 'Times New Roman', serif"
    display-engraved: "'Copperplate', serif"
  roles:
    hero-title:
      fontFamily: "{typography.families.sans}"
      fontSize: "14px"
      fontWeight: 700
      lineHeight: 1.4
      letterSpacing: "0.06em"
      textTransform: "uppercase"
    section-title:
      fontFamily: "{typography.families.sans}"
      fontSize: "12px"
      fontWeight: 700
      lineHeight: 1.35
      letterSpacing: "0.06em"
      textTransform: "uppercase"
    editorial-cta:
      fontFamily: "{typography.families.sans}"
      fontSize: "11px"
      fontWeight: 400
      lineHeight: 1.45
      letterSpacing: "0.06em"
      textTransform: "uppercase"
    nav-link:
      fontFamily: "{typography.families.sans}"
      fontSize: "11px"
      fontWeight: 400
      lineHeight: 1.5
      letterSpacing: "0.05em"
      textTransform: "uppercase"
    drawer-heading:
      fontFamily: "{typography.families.sans}"
      fontSize: "11px"
      fontWeight: 700
      lineHeight: 1.4
      letterSpacing: "0.06em"
      textTransform: "uppercase"
    product-title:
      fontFamily: "{typography.families.sans}"
      fontSize: "11px"
      fontWeight: 400
      lineHeight: 1.45
      letterSpacing: "0.04em"
      textTransform: "uppercase"
    product-price:
      fontFamily: "{typography.families.sans}"
      fontSize: "11px"
      fontWeight: 400
      lineHeight: 1.45
      letterSpacing: "0.04em"
    micro-legal:
      fontFamily: "{typography.families.sans}"
      fontSize: "10px"
      fontWeight: 400
      lineHeight: 1.55
      letterSpacing: "0.04em"
      textTransform: "uppercase"
    button-label:
      fontFamily: "{typography.families.sans}"
      fontSize: "11px"
      fontWeight: 500
      lineHeight: 1.0
      letterSpacing: "0.06em"
      textTransform: "uppercase"
rounded:
  none: "0px"
  circle: "9999px"
spacing:
  grid-hairline: "4px"
  xs: "8px"
  sm: "16px"
  md: "24px"
  lg: "32px"
  editorial-gutter: "68px"
  header-desktop: "80px"
  header-mobile: "60px"
  section-y: "120px"
elevation:
  flat: "none"
  frosted-blur: "blur(24px)"
components:
  button-primary:
    height: "44px"
    backgroundColor: "{colors.ink-primary}"
    textColor: "{colors.ink-inverse}"
    border: "1px solid {colors.border-strong}"
    rounded: "{rounded.none}"
    padding: "0 24px"
  button-secondary-disabled:
    height: "44px"
    backgroundColor: "{colors.surface-disabled}"
    textColor: "{colors.ink-disabled}"
    border: "1px solid {colors.border-muted}"
    rounded: "{rounded.none}"
    padding: "0 24px"
  input-underline:
    height: "44px"
    backgroundColor: "transparent"
    textColor: "{colors.ink-primary}"
    placeholderColor: "{colors.ink-secondary}"
    borderBottom: "1px solid {colors.border-strong}"
    rounded: "{rounded.none}"
  product-card:
    aspectRatio: "4 / 5"
    imageBackground: "{colors.surface-product}"
    metadataBackground: "{colors.canvas}"
    rounded: "{rounded.none}"
    gridGap: "{spacing.grid-hairline}"
  drawer-half:
    width: "50vw"
    maxWidth: "720px"
    backgroundColor: "{colors.surface-glass}"
    backdropFilter: "{elevation.frosted-blur}"
    rounded: "{rounded.none}"
    shadow: "{elevation.flat}"
  drawer-third:
    width: "33.333vw"
    maxWidth: "480px"
    backgroundColor: "{colors.surface-glass}"
    backdropFilter: "{elevation.frosted-blur}"
    rounded: "{rounded.none}"
    shadow: "{elevation.flat}"
  mega-menu:
    width: "100vw"
    columns: 6
    backgroundColor: "{colors.surface-glass}"
    backdropFilter: "{elevation.frosted-blur}"
    rounded: "{rounded.none}"
    shadow: "{elevation.flat}"
---

# Saint Laurent (`ysl.com`) — Design System Specification

> **Source Reference:** Extracted from live desktop (`1440×900`) and mobile (`407×744`) inspection of `https://www.ysl.com/en-us` across the Homepage, 6-column `WOMEN` Mega-Menu, Search Drawer, Newsletter Drawer, Spring 27 Collection Page, and Women's Handbags Category PLP with Filter Drawer.

---

## 1. Visual Theme & Atmosphere

- **Mood / Vibe:** **Brutalist Parisian Editorial** — austere, razor-sharp architectural luxury under Anthony Vaccarello's creative direction. The interface behaves like a contemporary Parisian monograph and gallery exhibition rather than a conventional e-commerce storefront.
- **Design Philosophy:** Monumental photography paired with whisper-quiet, museum-placard micro-typography. Every UI chrome element recedes into pure monochrome (`#000000` / `#FFFFFF`) so seasonal campaign films, moody lighting, and leather/metal craftsmanship supply 100% of the visual color.
- **UI Density:** Dual-tempo rhythm — alternating between expansive, zero-chrome `100vh` sticky-stacked cinema frames, airy `#FFFFFF` gallery intervals with generous outer margins (`10.6vw`–`19vw`), and high-precision edge-to-edge `4:5` commerce grids separated solely by `4px` white hairlines.
- **Surface Treatment:** Strictly flat (`box-shadow: none`) and orthogonal (`border-radius: 0px`) across all rectangular containers, cards, buttons, and inputs. Overlays never cast drop shadows; instead, they use high-opacity frosted white glass (`rgba(255, 255, 255, 0.90)` + `backdrop-filter: blur(24px)`) resting above flat dark or light viewport scrims.

---

## 2. Color Palette & Roles

Saint Laurent's UI is **strictly achromatic**. There are no brand accent hues, no colored promotional badges, and no semantic blue/green/orange UI chrome. All chromatic presence belongs exclusively to editorial photography and product imagery.

| Semantic Token | Value | Functional Role / Usage |
| :--- | :--- | :--- |
| `{colors.canvas}` | `#FFFFFF` | Primary page canvas, solid scrolled header, top announcement bar, PLP metadata area, and footer background. |
| `{colors.surface-product}` | `#F6F5F3` | Warm alabaster/stone `4:5` rectangular backdrop for studio cutout product photography on PLPs and carousels. |
| `{colors.surface-glass}` | `rgba(255, 255, 255, 0.90)` | Frosted translucent white surface for the 6-column mega-menu, `720px` search/newsletter drawers, `480px` filter drawer, and sticky PLP utility bar (always paired with `backdrop-filter: blur(24px)`). |
| `{colors.surface-media-fallback}` | `#151B17` | Deep charcoal-slate video container and poster fallback behind full-bleed Brightcove campaign films. |
| `{colors.surface-disabled}` | `#E5E5E5` | Flat neutral gray fill for inactive/disabled buttons (`SEND`, `CLEAR`). |
| `{colors.ink-primary}` | `#000000` | Primary ink across headings, navigation, product titles, prices, body copy, active underlines, selected radio fills, and primary CTA button fills. |
| `{colors.ink-secondary}` | `#767676` | Muted neutral gray for active open header triggers (e.g., `WOMEN` while mega-menu is expanded), hovered product card title & price text, input placeholders (`SEARCH`, `FIRST NAME`), and secondary metadata. |
| `{colors.ink-disabled}` | `#8C8C8C` | Low-contrast uppercase label ink inside `#E5E5E5` disabled buttons. |
| `{colors.ink-inverse}` | `#FFFFFF` | Inverse ink over dark campaign imagery (transparent hero header nav, `SAINT LAURENT` wordmark, hero `h2`/`h3` stack) and inside solid `#000000` primary buttons. |
| `{colors.border-strong}` | `#000000` | Crisp `1px` bottom-only border on text/search inputs, `1px` circular radio button rings, and primary button borders. |
| `{colors.border-muted}` | `#B0B0B0` | `1px` structural outline on disabled secondary buttons (`CLEAR`). |
| `{colors.grid-hairline}` | `#FFFFFF` | `4px` negative-space grid gutter slicing edge-to-edge `#F6F5F3` PLP product tiles. |
| `{colors.scrim-dark}` | `rgba(0, 0, 0, 0.45)` | Flat dimmed viewport overlay beneath the open mega-menu and left of the Search drawer. |
| `{colors.scrim-light}` | `rgba(255, 255, 255, 0.55)` | Soft frosted veil over underlying page content beside the Filter and Newsletter drawers. |
| `{colors.control-media-pill}` | `rgba(255, 255, 255, 0.35)` | Subtle translucent circular fill for the bottom-right hero video play/pause toggle. |

---

## 3. Typography Rules

### Font Families (`@font-face` Hierarchy)
Extracted verbatim from `ysl.com` stylesheet declarations:
1. **Primary UI Grotesque (`HelveticaNeueLTStd`, fallback `Helvetica_Reg`):**
   - `HelveticaNeueLTStd`: weights `400` and `500` (`font-display: swap`) — drives 98% of the interface (navigation, hero titles, buttons, product cards, prices, drawers, inputs, footer).
   - `Helvetica_Reg`: weights `400` and `700` — auxiliary grotesque fallback for bold headers (`READY TO WEAR`, `FILTERS`, `NEWSLETTER`).
   - Full CSS stack: `'HelveticaNeueLTStd', 'Helvetica_Reg', 'Helvetica Neue', Helvetica, Arial, sans-serif`.
2. **Heritage Editorial Serif (`BemboStd`):** Weight `400` (`font-display: swap`) — reserved strictly for rare legacy maison editorial copy.
3. **Engraved Accent Display (`Copperplate`):** Weights `400` and `700` — reserved for special archival/maison capsule titles.
4. **Brand Wordmark (`SAINT LAURENT`):** Always rendered as the custom inline SVG interlocking display serif ligature (`N`–`T`–`L`–`A` extended ligatures) using `fill: currentColor` (`#FFFFFF` over dark hero media, `#000000` on light/frosted surfaces). **Never substitute plain HTML text for the wordmark.**

### Compressed Micro-Typographic Scale (`10px–14px`)
Saint Laurent deliberately rejects conventional SaaS/editorial display scales (`36px–72px`). Almost the entire interface operates inside a **compressed `10px–14px` uppercase band**, relying on weight (`400` vs `700`), tracking (`0.04em–0.06em`), and vast negative space to establish hierarchy.

| Role | Font Family | Size | Weight | Line Height | Tracking | Case & Formatting |
| :--- | :--- | :--- | :--- | :--- | :--- | :--- |
| **Hero Campaign Title (`h2`)** | `HelveticaNeueLTStd` | `14px` | `700` / `500` | `1.4` | `0.06em` | `UPPERCASE` — centered bottom overlay (`WOMEN'S SPRING 27`) |
| **Editorial Section Title (`h2`)** | `HelveticaNeueLTStd` | `12px` | `700` | `1.35` | `0.06em` | `UPPERCASE` — centered below double portrait cards (`HANDBAGS`, `SHOES`) |
| **Hero / Editorial CTA (`h3`)** | `HelveticaNeueLTStd` | `11px` | `400` | `1.45` | `0.06em` | `UPPERCASE` — paired below `h2` (`DISCOVER`, `VIEW`, `EXPLORE`) |
| **Header & Mega-Menu Nav** | `HelveticaNeueLTStd` | `11px` | `400` (`700` col headers) | `1.5` | `0.05em` | `UPPERCASE` — single-line links, bold column headers (`READY TO WEAR`) |
| **Drawer Header & Form Label** | `HelveticaNeueLTStd` | `11px` | `700` | `1.4` | `0.06em` | `UPPERCASE` — `FILTERS`, `NEWSLETTER`, `FIRST NAME`, `EMAIL *` |
| **Product Card Title** | `HelveticaNeueLTStd` | `11px` | `400` | `1.45` | `0.04em` | `UPPERCASE` — forced via CSS even when source copy is mixed case (`SIMONE MEDIUM IN SOFT LEATHER`) |
| **Product Card Price** | `HelveticaNeueLTStd` | `11px` | `400` | `1.45` | `0.04em` | Tabular figures; **mandatory space after currency symbol** (`$ 4,200`, `$ 3,950`) |
| **Product Status Line** | `HelveticaNeueLTStd` | `10px–11px` | `400` | `1.4` | `0.05em` | `UPPERCASE` — plain text below price (`PRE-ORDER`, `JOIN THE WAITLIST`, `ONLINE EXCLUSIVE`) |
| **Button Label** | `HelveticaNeueLTStd` | `11px` | `500` | `1.0` | `0.06em` | `UPPERCASE` — centered inside `44px` button (`APPLY (435)`, `CLEAR`, `SEND`) |
| **Announcement / Legal Micro** | `HelveticaNeueLTStd` | `10px` | `400` | `1.55` | `0.04em` | `UPPERCASE` — `1px` underline restricted strictly to inline legal links (`PRIVACY POLICY`) |

---

## 4. Component Stylings

### 4.1 Global 3-Zone Header & Announcement Strip
- **Dimensions:** `80px` height on desktop (`1440×80px`), `60px` on mobile (`407×60px`); `padding: 0 32px` desktop (`0 20px` mobile).
- **Optional Promo Banner (PLP):** `54px` tall pure `#FFFFFF` strip stacked above the header with centered `10px` uppercase copy and a far-right `1px`-stroke `×` dismiss icon.
- **3-Zone Flex Architecture:**
  - **Left (Primary Nav):** `GIFTS`, `WOMEN`, `MEN`, `SL PRODUCTIONS`, `■ RIVE DROITE` (prefixed with a crisp solid `6px` square glyph `■`).
  - **Center:** Centered inline SVG `SAINT LAURENT` wordmark.
  - **Right (Secondary Nav + Utilities):** `LA MAISON`, `STORES`, `SERVICES`, `LOGIN` + three `1px`-stroke minimalist icons (`Search`, `Wishlist Heart`, `Shopping Bag`).
- **Scroll & Color State Machine:**
  1. **At `y = 0` over dark Hero:** `background: transparent`, `color: #FFFFFF`.
  2. **Scrolling Down:** Auto-hides smoothly (`transform: translateY(-100%)`).
  3. **Scrolling Up / Over Light Surfaces:** Reveals cleanly; transitions to solid `#FFFFFF` or frosted `{colors.surface-glass}` with `#000000` ink over white sections, PLPs, and footer.

### 4.2 6-Column Frosted Mega-Menu
- **Surface:** Full-width (`100vw`) frosted white panel (`rgba(255, 255, 255, 0.90)` + `backdrop-filter: blur(24px)`) extending seamlessly beneath the `80px` header; razor-sharp `0px` bottom edge with zero shadow, sitting above a `rgba(0, 0, 0, 0.45)` lower viewport scrim.
- **Active Trigger Indicator:** Opening `WOMEN` switches header ink to `#000000` and dims the active `WOMEN` tab to `#767676`.
- **Grid Structure:** 6 equal columns (`READY TO WEAR`, `SHOES`, `HANDBAGS`, `SMALL LEATHER GOODS`, `ACCESSORIES`, `JEWELRY`). Each column uses a bold `11px` uppercase heading, whitespace-grouped capsule links (`SPRING 27`, `LE SMOKING`, blank gap, category list, blank gap), and a terminal `VIEW ALL` link.

### 4.3 Hero & Sticky Editorial Media Blocks
- **Sticky Cinema Frames:** Full-bleed `100vw × 100vh` (`1440×900px`) `<article>` sections with `position: sticky; top: 0` so subsequent campaign frames glide directly over the previous frame like physical gallery plates.
- **Bottom-Center Caption Stack:** Positioned ~`44px` from bottom edge; centered `h2` (`WOMEN'S SPRING 27`), `h3` (`DISCOVER`), and a thin downward chevron `⌄` (`12px` wide, `1px` stroke).
- **Video Playback Control:** Bottom-right `32px × 32px` circular button (`border-radius: 9999px`, `background: rgba(255, 255, 255, 0.35)`, `#FFFFFF` pause/play glyph) — one of only two circular shapes permitted in the system.

### 4.4 Buttons & Editorial Text CTAs
- **Primary Solid CTA (e.g., `APPLY (435)`):** `height: 44px`, `background: #000000`, `color: #FFFFFF`, `border: 1px solid #000000`, `border-radius: 0px`, `11px` uppercase (`letter-spacing: 0.06em`).
- **Disabled Primary CTA (`SEND`):** `height: 44px`, `background: #E5E5E5`, `color: #8C8C8C`, `border: none`, `border-radius: 0px`.
- **Disabled Secondary Outline CTA (`CLEAR`):** `height: 44px`, `background: #E5E5E5`, `color: #8C8C8C`, `border: 1px solid #B0B0B0`, `border-radius: 0px`.
- **Unbordered Editorial & Footer CTAs:** Zero button chrome — either stacked centered uppercase pairs (`HANDBAGS` / `VIEW`) or inline uppercase links with a trailing thin right chevron (`MAKE AN APPOINTMENT >`, `SUBSCRIBE TO THE NEWSLETTER >`, `UNITED STATES $ / EN >`).

### 4.5 PLP Product Cards (`<article>`)
- **Geometry:** Strict `4:5` (`0.800`) portrait aspect ratio (`477.33px × 596.66px` at `1440px`), `border-radius: 0px`, `background: #F6F5F3` warm alabaster studio tile.
- **Wishlist Action:** Top-right `18px × 18px` minimalist `1px`-stroke heart `<button>` (`aria-label="wishlist-icon"`).
- **Resting State:** Centered front-facing studio product cutout with generous breathing room inside `#F6F5F3`; centered `80px–88px` `#FFFFFF` metadata block below (`Title`, `$ X,XXX`, optional plain-text status such as `PRE-ORDER`, `JOIN THE WAITLIST`, or `ONLINE EXCLUSIVE`).
- **Hover State:**
  - Swaps studio cutout to full-bleed `4:5` on-model editorial photography inside a 4-slide horizontal `Swiper` carousel.
  - Reveals ultra-thin `<` and `>` edge arrows (`16px` horizontal inset, vertically centered) and minimal `1px`-tall horizontal progress dash indicators centered near the bottom edge of the image (`#000000` active segment, `rgba(0, 0, 0, 0.20)` inactive segments).
  - Dims the product title and price ink from `#000000` to `#767676` while keeping availability text (`PRE-ORDER`) crisp `#000000`.

### 4.6 Frosted Slide-Over Drawers (`Search`, `Newsletter`, `Filter`)
- **Widths:** `720px` (`50vw` at `1440px`) for Search and Newsletter drawers; `480px` (`33.33vw`) for the PLP Filter drawer; `100vw` on mobile.
- **Surface:** `rgba(255, 255, 255, 0.90)` + `backdrop-filter: blur(24px)`, `border-radius: 0px`, `box-shadow: none`.
- **Header:** Centered `11px` bold uppercase title (`FILTERS`, `NEWSLETTER`) aligned with a far-right `1px`-stroke `×` close button.
- **Filter Accordions:** Borderless vertical list (`GENDER`, `CATEGORY`, `COLOR`, `MATERIAL`, `SUSTAINABILITY FEATURES`, `PRICE`) with right-aligned thin `⌄` chevrons and `28px` vertical rhythm — **no horizontal divider lines between rows**.
- **Drawer Footer (Filters):** Sticky bottom bar (`padding: 24px`) with two equal-width `44px` buttons separated by an `8px` gap (`CLEAR` left, `APPLY (435)` right).

### 4.7 Minimalist Form Inputs & Radios
- **Bottom-Border Text & Search Inputs:** `height: 44px`, `background: transparent`, `border: none`, `border-bottom: 1px solid #000000`, `border-radius: 0px`. Label sits flush left above in `11px` bold uppercase `#000000`; placeholder renders in `11px` regular uppercase `#767676` (`SEARCH`, `FIRST NAME`, `LAST NAME`, `EMAIL`). Search input places a subtle magnifying glass icon flush right (`388px × 44px` field width inside the `720px` drawer).
- **Custom Radio Controls:** `14px × 14px` circle (`border-radius: 9999px`, `border: 1px solid #000000`, transparent fill); selected state fills the entire circle solid `#000000`. Paired with `11px` uppercase labels (`SORT BY DEFAULT`, `MISS, MRS, MS`, `MX`, `MR`, `I'D RATHER NOT SAY`).

### 4.8 Architectural Footer
- **Desktop Layout:** Pure `#FFFFFF` container (`1376px × 444px` at `1440px`, `32px` side padding) housing 4 centered `172.66px`-wide columns (`~68px` column gap) of `10px–11px` uppercase utility links (`SHIPPING TO`, `CLIENT SERVICE`, `LEGAL`, `CAREERS / SUSTAINABILITY`), followed by a centered monochrome social icon row (`Facebook`, `Instagram`, `YouTube`, `TikTok`).

---

## 5. Layout Principles

Saint Laurent enforces a deliberate **Dual-Grid Dichotomy** between full-bleed commercial density and museum-framed editorial restraint:

| Mode | Where Used | Columns | Outer Margin (`1440px`) | Gutter | Image Geometry |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Full-Bleed Cinema** | Homepage Hero & Sticky Campaigns | `1` (`100vw`) | `0px` | `0px` | `1440×900px` (`100vw × 100vh`) |
| **Full-Bleed Commerce Grid** | Category PLP (`/ca/shop-women/handbags`) | `3` (or `6` via `VIEW BY 6`) | `0px` | **`4px` (`#FFFFFF`)** | `477.33×596.66px` (`4:5` exact) |
| **Gallery Double Showcase** | Homepage `HANDBAGS` / `SHOES` Block | `2` | `152.8px` (`~10.6vw`) | `68px` | `533.2×666.5px` (`4:5` exact) |
| **Curated Collection Grid** | Editorial Collection Pages (`Spring 27`) | `3` | `272.7px` (`~19vw`) | `68px` | `252.9×316.1px` (`4:5` exact) |

### PLP Utility & Category Controls
- **Category Quick-Slider:** Horizontal row of signature line thumbnails (`SAC DE JOUR`, `SIMONE`, `MOMBASA`, `AMALIA`, `ICARE`, `JAMIE`) above the product grid.
- **Sticky PLP Utility Bar:** `padding: 16px 32px`, translucent frosted white when pinned during scroll; left-aligned category dropdown (`HANDBAGS ⌄`), right-aligned density toggle (`VIEW BY 6`) and drawer trigger (`FILTER ⌄`).

### Spacing Scale (`4px` Base Unit)
- `4px` — PLP grid hairline gutter
- `8px` — Action button pair gap (`CLEAR` / `APPLY`), micro vertical label spacing
- `16px` — Component internal padding, icon-to-label gap
- `24px–32px` — Drawer padding, global header & utility bar horizontal inset
- `68px` — Signature editorial column gutter (double block, collection grid, footer columns)
- `80px` — Desktop header height & standard PLP card metadata block height
- `120px–160px` — Generous vertical breathing room separating `#FFFFFF` editorial blocks

---

## 6. Depth & Elevation

**Zero-Shadow Mandate:** `box-shadow: none` is strictly enforced on every card, button, header, input, mega-menu, and drawer. Visual layering is achieved exclusively through four architectural primitives:

1. **Sticky `100vh` Curtain Stacking:** Full-bleed campaign `<article>` sections pin at `top: 0` with ascending `z-index` values so scrolling pulls the next editorial plate cleanly up over the previous one.
2. **Frosted White Glass:** `background: rgba(255, 255, 255, 0.90)` combined with `backdrop-filter: blur(24px)` lets dark photography and product silhouettes softly bleed through navigation panels, sticky PLP bars, and slide-over drawers.
3. **Flat Viewport Scrims:** Unblurred dark (`rgba(0, 0, 0, 0.45)`) or light (`rgba(255, 255, 255, 0.55)`) flat veils separate active drawers from underlying content.
4. **Hairline Structure:** `1px` bottom input rules and `4px` `#FFFFFF` grid hairlines define boundaries without boxes or bevels.

### Z-Index Scale & Motion Guidelines
- **Z-Index Hierarchy:** `0` Base Canvas → `10–30` Sticky `100vh` Editorial Curtains → `100` Sticky PLP Utility Bar → `500` Fixed Global Header → `900` Backdrop Scrim → `1000` Mega-Menu & Slide-Over Drawers.
- **Motion:** Measured, architectural, and non-bouncy. Use crisp `200ms–300ms cubic-bezier(0.25, 0.1, 0.25, 1)` transitions for header hide/reveal (`transform`), drawer entrance, `Swiper` horizontal slide transforms, and PLP card hover image swaps. Never use spring physics, elastic bounces, or playful micro-animations.

---

## 7. Do's and Don'ts

| DO | DON'T |
| :--- | :--- |
| **DO** enforce `border-radius: 0px` on all cards, buttons, inputs, mega-menus, and drawers (restrict `9999px` strictly to `14px` radios and the `32px` video pause control). | **DON'T** add `4px`, `8px`, or `12px` rounded corners or pill-shaped buttons anywhere in the UI. |
| **DO** keep all UI typography within the compressed `10px–14px` uppercase grotesque band (`HelveticaNeueLTStd`), letting photography supply scale and drama. | **DON'T** use oversized `48px–72px` hero headlines, Title Case navigation links, or decorative font pairings in core UI chrome. |
| **DO** maintain a strict achromatic UI (`#000000`, `#FFFFFF`, `#F6F5F3`, `#767676`, `#E5E5E5`) so photography and leather goods provide all color. | **DON'T** introduce chromatic brand accent buttons, colorful discount/sale tags, or gradient fills. |
| **DO** format all product prices with a space between the currency symbol and digits (e.g., `$ 4,200`, `$ 3,950`) and render statuses (`PRE-ORDER`) as plain uppercase text below the price. | **DON'T** attach floating colored corner badges (`NEW`, `SALE`, `PRE-ORDER`) over product photography. |
| **DO** frame all product photography in exact `4:5` portrait tiles on `#F6F5F3` separated by `4px` `#FFFFFF` hairline gutters. | **DON'T** use `1:1` square product tiles, heavy card borders, or drop shadows around product cards. |
| **DO** style all text and search inputs as transparent `44px` fields with a single `1px solid #000000` bottom border only. | **DON'T** render 4-sided boxed inputs, gray filled input wells, or glowing blue focus rings. |
| **DO** layer mega-menus and drawers with `rgba(255, 255, 255, 0.90)` + `backdrop-filter: blur(24px)` and `box-shadow: none`. | **DON'T** apply Material-style drop shadows (`box-shadow: 0 8px 24px ...`) to overlays, cards, or headers. |
| **DO** render the `SAINT LAURENT` interlocking serif ligature wordmark strictly as an inline `currentColor` SVG. | **DON'T** approximate the logo in plain HTML text or alter the interlocking `T`–`L` ligature geometry. |

---

## 8. Responsive Behavior

Verified across desktop (`1440×900`) and mobile (`407×744`):

| Breakpoint | Header | Editorial Showcases | Category PLP Grid | Drawers & Mega-Menu | Footer |
| :--- | :--- | :--- | :--- | :--- | :--- |
| **Desktop (`≥ 1200px`)** | `80px` height; 3-zone inline nav (`GIFTS`…`RIVE DROITE` left, SVG wordmark center, secondary nav + 3 icons right). | 2-col `4:5` (`533×666px`), `68px` gutter, `153px` outer margins; 3-col curated collection (`253×316px`, `273px` margins). | Full-bleed 3-col (`477×597px`) or dense 6-col (`VIEW BY 6`), `4px` `#FFFFFF` gutters, `0px` outer margin. | Full-width 6-col frosted mega-menu; `720px` (`50vw`) Search/Newsletter drawers; `480px` (`33.3vw`) Filter drawer. | 4 centered `172.6px` columns (`68px` gap) inside `1376px` container + centered social row. |
| **Tablet (`768px–1199px`)** | `64px–72px` height; primary nav condenses into drawer menu trigger while keeping centered wordmark + utility icons. | 2-col `4:5` portraits with proportionally scaled `32px–48px` gutter and `48px–80px` outer margins. | Full-bleed 2-col or 3-col `4:5` grid retaining `4px` `#FFFFFF` hairlines. | Right-anchored frosted sheets (`60vw–75vw`); accordion navigation drawer. | 2×2 centered column grid (`32px` side padding) + centered social row. |
| **Mobile (`< 768px`, verified `407×744`)** | `60px` height; left `Menu` hamburger trigger, centered `SAINT LAURENT` SVG wordmark, compact right utility icons. | Single-column stacked `4:5` portraits (`310×388px`) centered with generous `~48px` left/right gallery margins. | 2-col (or 1-col toggle) edge-to-edge `4:5` grid preserving `4px` `#FFFFFF` gutters; hover swap becomes tap/swipe carousel. | Full-viewport `100vw` frosted slide-over sheets for Menu, Search, Newsletter, and Filters. | 6 stacked centered uppercase link lists (`20px` side padding, `367×578px` block) + centered social icons. |

---

## 9. Agent Prompt Guide

### Reference CSS Custom Properties & Base Primitives
Drop this foundational token stylesheet directly into any web project implementing the `ysl.com` design system:

```css
:root {
  /* Colors — Monochrome Architecture */
  --ysl-canvas: #FFFFFF;
  --ysl-surface-product: #F6F5F3;
  --ysl-surface-glass: rgba(255, 255, 255, 0.90);
  --ysl-surface-media-fallback: #151B17;
  --ysl-surface-disabled: #E5E5E5;

  --ysl-ink-primary: #000000;
  --ysl-ink-secondary: #767676;
  --ysl-ink-disabled: #8C8C8C;
  --ysl-ink-inverse: #FFFFFF;

  --ysl-border-strong: #000000;
  --ysl-border-muted: #B0B0B0;
  --ysl-grid-hairline: #FFFFFF;
  --ysl-scrim-dark: rgba(0, 0, 0, 0.45);
  --ysl-scrim-light: rgba(255, 255, 255, 0.55);
  --ysl-control-media-pill: rgba(255, 255, 255, 0.35);

  /* Typography */
  --ysl-font-sans: 'HelveticaNeueLTStd', 'Helvetica_Reg', 'Helvetica Neue', Helvetica, Arial, sans-serif;
  --ysl-font-serif: 'BemboStd', Georgia, 'Times New Roman', serif;
  --ysl-font-display: 'Copperplate', serif;

  /* Spacing & Geometry */
  --ysl-radius-none: 0px;
  --ysl-radius-circle: 9999px;
  --ysl-gutter-plp: 4px;
  --ysl-gutter-editorial: 68px;
  --ysl-header-height-desktop: 80px;
  --ysl-header-height-mobile: 60px;

  /* Elevation & Motion */
  --ysl-shadow-none: none;
  --ysl-blur-glass: blur(24px);
  --ysl-ease: cubic-bezier(0.25, 0.1, 0.25, 1);
  --ysl-duration: 250ms;
}

.ysl-btn-primary {
  height: 44px;
  padding: 0 24px;
  background: var(--ysl-ink-primary);
  color: var(--ysl-ink-inverse);
  border: 1px solid var(--ysl-border-strong);
  border-radius: var(--ysl-radius-none);
  font-family: var(--ysl-font-sans);
  font-size: 11px;
  font-weight: 500;
  letter-spacing: 0.06em;
  text-transform: uppercase;
  cursor: pointer;
}

.ysl-input-underline {
  width: 100%;
  height: 44px;
  background: transparent;
  border: none;
  border-bottom: 1px solid var(--ysl-border-strong);
  border-radius: var(--ysl-radius-none);
  font-family: var(--ysl-font-sans);
  font-size: 11px;
  letter-spacing: 0.04em;
  color: var(--ysl-ink-primary);
  outline: none;
}

.ysl-input-underline::placeholder {
  color: var(--ysl-ink-secondary);
  text-transform: uppercase;
}

.ysl-glass-panel {
  background: var(--ysl-surface-glass);
  backdrop-filter: var(--ysl-blur-glass);
  -webkit-backdrop-filter: var(--ysl-blur-glass);
  border-radius: var(--ysl-radius-none);
  box-shadow: var(--ysl-shadow-none);
}

.ysl-plp-grid {
  display: grid;
  grid-template-columns: repeat(3, 1fr);
  gap: var(--ysl-gutter-plp);
  background: var(--ysl-grid-hairline);
}

.ysl-product-tile {
  aspect-ratio: 4 / 5;
  background: var(--ysl-surface-product);
  border-radius: var(--ysl-radius-none);
}
```

### Copy-Pasteable LLM System Prompt Snippet
Use this instruction when generating new pages (Homepage, PLP, PDP, Drawer, Checkout) with Google Stitch, Antigravity, Cursor, or Claude Code:

```text
Follow design.md strictly to build a Saint Laurent (ysl.com) Brutalist Parisian Editorial interface:
1. Enforce an achromatic palette (#FFFFFF canvas, #000000 ink/CTAs, #F6F5F3 4:5 studio product tiles, #767676 muted hover/placeholder ink, #E5E5E5 disabled fills) with zero chromatic UI accent colors.
2. Enforce 0px border-radius and box-shadow: none everywhere (only 14px radio circles and 32px video pause controls are circular).
3. Keep all UI typography inside the compressed 10px–14px uppercase Helvetica Neue grotesque scale (0.04em–0.06em tracking); never generate large display hero headlines.
4. Format all prices with a space after the currency symbol (e.g., "$ 4,200") and render status lines (PRE-ORDER, ONLINE EXCLUSIVE) as plain uppercase text below the price.
5. Use full-bleed 100vh sticky campaign frames for editorial impact, edge-to-edge 3-column 4:5 grids with 4px #FFFFFF gutters for PLPs, bottom-border-only 44px inputs, and frosted white glass (rgba(255, 255, 255, 0.90) + backdrop-filter: blur(24px)) for mega-menus and slide-over drawers.
```
