# 06: Calendar data and Feed

**What to build:** A user can fetch their Library's Releases for month, year and agenda views, and subscribe to a private Feed in any calendar app.

**Blocked by:** 05 Movies: search, detail and Track

**Status:** ready-for-agent

- [ ] Month, year and agenda endpoints return the user's Library Releases, with movies shown for the user's Region (fallback: earliest anywhere)
- [ ] Agenda ends with a "Later" group for quarter, year and TBA precision; month data marks month-precision Releases for banner display
- [ ] Media type filter on all calendar endpoints
- [ ] One Feed per user: secret token URL, only a hash stored, regenerating invalidates the old URL, optional `?type=` filter
- [ ] Feed contains only day-precision Releases as all-day events with UIDs derived from the Release key, so calendar apps update instead of duplicating
- [ ] Per-Item "add to calendar" ICS download
- [ ] The `ical` package is moved over from `ryot-calendar-sync`
