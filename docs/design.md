# Design

Dark, soft-cornered, icon-first. Colour always means something. The code calls this style 4.

**See every element:** run `make run` and open http://localhost:8080/design. That page uses the app's own code, so it is always current.

## Where it lives

The app is the source of truth for exact values:

- **Colours, corners, fonts, grain:** `web/src/app.css`
- **Shared styles** (buttons, fields, panels): `web/src/lib/style.ts`
- **Icons and components:** `web/src/lib/ui/`
- **Logo and browser tab icon:** `web/static/logo.svg`, an H in the movie, series and game colours

Reuse these before adding anything new. Show each new shared component or style on the design page (`web/src/routes/design/`); a test fails if one is missing.

## Rules

1. **Soften corners.** The search bar (14 px) is the roundest; smaller elements get smaller corners. Only people are circles.
2. **Give colour one meaning each:**

   | Colour | Means |
   |---|---|
   | Blue | Action, or coming soon |
   | Coral | Movie |
   | Lavender | Series |
   | Mint | Game |
   | Green | Tracked |
   | Peach | Add to Collection |
   | Amber | Delayed, nothing else |
   | Red | Error, untrack, Removed Item or dropped Release |

3. **Tint, don't fill.** Put a full-colour icon on a 15–20% tint. Only primary actions, switched-on buttons and countdowns within 14 days are solid.
4. **Icons before words.** Use an icon with a tooltip and `aria-label`; use text where an icon would be unclear.
5. **Icons are duotone:** 24 px grid, 1.6 px rounded stroke (1.8 to 2 px on buttons and ticks), 28% fill of the same colour. On an icon button or badge the icon is 70% of its size, rounded to even pixels; in the sidebar it is 22 px. The add-to-Collection folder is solid.
6. **Space Grotesk** for titles and big numbers, **Inter** for the rest. Both ship with the app.
7. **Depth comes from tint, surfaces and film grain.** No shadows or glows, except behind an Item card's title, to keep it readable.
8. **Show each fact once.**
9. **Fill the width.** Pages use all the space beside the sidebar. Admin and the Collections list are centred at three quarters of it on wide screens. What does not fit wraps to a new line; nothing scrolls sideways. Every cover grid uses the largest covers up to 250 px wide that fit its width (`coverLayout`), so covers are the same size on every page. `CoverGrid` shows whole rows only; Discover, Library and Collections list every Item.

## Layouts

- **Every page:** near-black sidebar on the left with an icon and a name per page, the current one on a tint. Each row, icon and name together, is centred. Collapse, at its bottom, shrinks it to icons; the browser remembers that. Phones have a top bar with icons. Search sits above each Collection.
- **Calendar:** the start page. One switch picks Agenda, Month or Year, a second the Media type or All. Agenda lists the next 7 days, then each month, then Later, beside the latest date changes. The Feed button beside the title opens the Feed URL.
- **Discover and Library:** one header (`BrowseHeader`): title and search on one line, then two switches, then a grid of Item cards. The first switch picks the list: Upcoming / Popular / Trending on Discover, Upcoming / Released on Library. The second picks the Media type and also narrows the search. Search results take the place of the grid. Discover is where users find new Items; an empty Upcoming list in the Library links there.
- **Collection:** grid of Item cards.
- **Collections list:** rows, two across on wide screens.
- **Item card:** a clear cover in an outlined card, with the title on a dark fade at the bottom of the cover, then a plain grey footer with a badge for Media type and countdown, and buttons. Pointing at it adds a frame in the colours of the cover. The folder button lists the Collections on the cover itself, ticked where the Item is, to add or remove it in place. The same Track button is used everywhere.
- **Profile:** the user's picture in the sidebar leads here. A picture card with Log out on the left, Account and Preferences on the right.
- **Item page:** wide backdrop header, main column, facts sidebar.

The style began as [these mockups](https://claude.ai/artifact/WuWuiHW8sUyEiPvK4GGqhT). Where they differ, the app and this page win.
