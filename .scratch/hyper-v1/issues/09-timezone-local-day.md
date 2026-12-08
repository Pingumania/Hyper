# 09: Time zone and episode Local day

**What to build:** Episodes appear on the day a user can actually watch them: each user has a Time zone, and episode Releases are shown on their Local day computed from the Air time table.

**Blocked by:** 06 Calendar data and Feed, 08 Series and episodes

**Status:** ready-for-agent

- [ ] Users have a stored Time zone settable through the API
- [ ] "Today" for Released, countdown and Upcoming uses the user's Time zone; server jobs without a user use the instance `TZ` (default UTC)
- [ ] Air time table as Go data in the TMDB adapter: networks (TMDB network ID to time zone and release time) and countries (origin country to time zone and assumed broadcast time); lookup first network, then first origin country, else unshifted
- [ ] Only entries verified against recorded TMDB fixtures are included
- [ ] Local day is computed in one function and used by calendar data, the Feed, countdown and Released; stored Release dates stay TMDB's day
- [ ] Date changes compare stored provider days only
- [ ] Tests cover a US prime-time episode for a Europe user, a streaming drop, and an unknown network
