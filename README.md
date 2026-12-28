# Matchy

<p align="center">
  <img src="Untitled_Artwork.gif" width="560" alt="A green mochi and a pink mochi meet, squish together into a heart, and the name Matchy is written around it.">
</p>

A dating website where two mochi meet, squish together and become a heart. People register, fill in a profile, browse others nearby, and chat once they like each other.

This is the 42 school project **Web Matcha**, based on version 6.2 of the subject ([en.subject.pdf](en.subject.pdf)). It covers the whole mandatory part and all five bonuses.

> **Status:** the whole mandatory part and the five bonuses work and are tested: all 15 steps of the [roadmap](#roadmap), and four extras. Two things still have to be tried for real: signing in with 42 and Google, which needs keys, and calls between different networks, which need a relay.

## Contents

- [What it does](#what-it-does)
- [Getting started](#getting-started)
- [Architecture](#architecture)
- [How matching works](#how-matching-works)
- [Security and privacy](#security-and-privacy)
- [Design](#design)
- [Roadmap](#roadmap)

## What it does

In Matchy a "like" is called a **squish**, because the subject asks for a better word. Two people who squish each other are a **match**.

### Mandatory part

| Area | Features |
| --- | --- |
| Account | Register with email, username, first name, last name and password. Confirm by email. Sign in with the username. Reset a forgotten password. Sign out with one click from any page |
| Profile | Gender, who you want to meet, biography, reusable tags, up to 5 pictures with one as the profile picture. Everything can be edited later, including name and email |
| Location | GPS, only with explicit consent. Otherwise you choose your city or neighbourhood yourself. It can be changed at any time |
| Browsing | Suggested profiles that fit both people's preferences. Sort and filter by age, distance, fame and common tags |
| Search | By age range, fame range, location and tags. Results sort and filter in the same way |
| Profile view | Squish or unsquish, see fame, online status or last visit, and whether they squished you or you are a match. Report a fake account, block a user |
| Activity | Who viewed your profile and who squished you |
| Chat | Real-time messages between matches, with an unread count on every page |
| Notifications | Real-time, for a squish, a profile view, a message, a match and an ended match. Unread count on every page |

### Bonus part

| Bonus | What it adds |
| --- | --- |
| OmniAuth | Sign in with 42 or Google |
| Photo gallery | Drag-and-drop upload, reordering, crop, rotate and filters |
| Map | Interactive map of users, for those who choose to appear on it |
| Video and audio calls | Direct browser-to-browser calls between matches |
| Dates | Propose a time and place to a match, who can accept, decline or suggest a change |

### Extras

| Extra | What it adds |
| --- | --- |
| Ideas to break the ice | First lines for a new chat, about tags both people have. Choosing one writes it in the input, ready to change |
| Typing | A small mochi bounces while the other person is writing |
| Saved preferences | Ages and distance in the profile, where the suggestions start from. The filters on the page still win |
| Nothing lost | Going back finds a list as it was left, unsaved profile changes are not dropped without a question, and signing in leads to the page that asked for it |
| Italian | Interface, error messages and emails, chosen by the browser or in the footer |

The subject only grades bonuses if the mandatory part is perfect, so they are built last.

## Getting started

Everything runs through [mise](https://mise.jdx.dev), which installs the right versions of Go, Node.js and the other tools. Docker must be installed separately.

```sh
mise trust && mise install
cp .env.example .env     # then replace change-me with your own password
mise run up
```

- App: <http://localhost:3042>
- Mail catcher, where every email the app sends appears: <http://localhost:8026>

Without mise, `docker compose up --build` starts the same stack.

### Commands

| Command | What it does |
| --- | --- |
| `mise run up`, `mise run down` | Builds and starts everything in Docker, or stops it and keeps the data. Starting also applies new migrations |
| `mise run reset` | Stops everything and **deletes the local database**, after asking |
| `mise run logs`, `mise run psql` | Follows the server log, opens the database |
| `mise run dev` | Server and client with hot reload, on <http://localhost:5173>. Stops the Docker copy of the app first |
| `mise run migrate` | Applies new SQL migrations |
| `mise run seed` | Adds 600 demo profiles, above the 500 the subject requires, and prints how to sign in as one. Running it again only adds what is missing |
| `mise run test` | Go and client tests, on a throwaway PostgreSQL database |
| `mise run e2e` | Browser tests in Chrome and Firefox |
| `mise run art` | Cuts the pictures the client uses out of the painted frames |
| `mise run lint` | golangci-lint, ESLint and type checks |
| `mise run check` | `lint`, `test` and `e2e`, one after the other. Run it before calling a step done |

Demo profiles use portraits made from ten painted mochi, never photos of real people. They live around 21 cities, mostly ones with a 42 campus, and have already visited and squished each other. Their shared password is `two mochi one heart`. Because it is public, the seed refuses to run when `BASE_URL` starts with `https`.

### Environment variables

Variables marked with a step are added when that step is built.

| Variable | Default | Purpose |
| --- | --- | --- |
| `PORT` | `3042` | HTTP and WebSocket port |
| `BASE_URL` | `http://localhost:3042` | Used in emailed links and to check request origins |
| `POSTGRES_PASSWORD` | none | Password of the Docker database |
| `DATABASE_URL` | none | PostgreSQL connection outside Docker, with the same password |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn` or `error` |
| `RATE_LIMIT_SCALE` | `1` | Multiplies the rate limits. Only the browser tests change it, because they all come from one address |
| `UPLOAD_DIR` | `./data/uploads` | Pictures, outside the public folder. In Docker they live in a volume |
| `SMTP_HOST`, `SMTP_PORT`, `SMTP_USER`, `SMTP_PASS` | the mail catcher | Outgoing email. Inside Docker, `DOCKER_SMTP_HOST` and `DOCKER_SMTP_PORT` replace the first two |
| `MAIL_FROM` | `Matchy <no-reply@matchy.local>` | Sender |
| `OAUTH_42_ID`, `OAUTH_42_SECRET` | empty | Bonus, step 11. Empty hides the button |
| `OAUTH_GOOGLE_ID`, `OAUTH_GOOGLE_SECRET` | empty | Bonus, step 11. Empty hides the button |
| `TURN_URL`, `TURN_SECRET` | empty | Bonus, step 14. Relay for calls between strict networks |

`.env` is ignored by git. Only `.env.example`, without real secrets, is committed.

GPS, camera and microphone only work over HTTPS or on `localhost`. To test from a phone, put the app behind HTTPS.

## Architecture

| Part | Choice | Why |
| --- | --- | --- |
| Server | Go with the standard `net/http` router | No framework at all, so well within the subject's micro-framework rule |
| Database | PostgreSQL with `pgx` | Relational, free, and every query is written by hand |
| Migrations | `goose` | Plain SQL files, applied in order |
| Real time | WebSocket with `coder/websocket` | One connection for chat, notifications, online status and call setup |
| Client | React and TypeScript, built with Vite | Allowed by the subject |
| Styling | Tailwind, with our own theme | Quick layout. The painted shapes are plain CSS and images |
| Map | Our own, with tiles from OpenStreetMap | A few formulas in [mercator.ts](web/src/pages/map/mercator.ts) instead of a library |
| Images | Go's `image` packages | Decode and re-encode every upload |
| Email | Go's `net/smtp`, with Mailpit locally | Nothing leaves your machine during development |
| Tests | Go's `testing`, Vitest and Playwright | Rules, SQL, client and real browsers |

There is no ORM, validation library or account manager, because the subject rules them out. Validation, sessions and OAuth are written in this repository.

The server is hexagonal: the rules sit in the middle and know nothing about HTTP or SQL.

```mermaid
flowchart LR
  Browser[React client] -- "HTTP: pages and actions" --> API[httpapi]
  Browser <-- "WebSocket: chat, notifications, presence" --> RT[realtime]
  API --> UC[Use cases]
  RT --> UC
  UC --> Domain[Domain rules]
  UC -- "through ports" --> PG[(PostgreSQL)]
  UC -- "through ports" --> Files[(Pictures)]
  UC -- "through ports" --> Mail[SMTP]
  Browser <-. "WebRTC call (bonus)" .-> Other[The other match]
```

### Layout

```
cmd/api/              server entry point; wire.go connects all the parts
cmd/seed/             demo profiles
internal/domain/      types and pure rules: matching, fame, validation
internal/domain/port/ interfaces the use cases need: storage, mail, pictures, clock
internal/usecase/     what users can do: register, squish, block, chat, plan a date
internal/adapter/
  httpapi/            routes, sessions, CSRF, rate limits, error responses
  realtime/           WebSocket hub: presence, chat, notifications, call signalling
  postgres/           all SQL
  mailer/, photos/    email, picture processing and storage
  oauth/              sign-in with 42 and Google (bonus)
internal/platform/    configuration, logging, password hashing, translations of messages
migrations/           numbered SQL files
art/frames/           the painted animation, one transparent picture per frame
art/export/           cuts the client's pictures out of those frames
web/src/
  pages/              one folder per page
  components/         shared interface parts
  mochi/              mascots, heart and match animation
  api/                HTTP and WebSocket clients, response types
  i18n/               English and Italian texts
e2e/                  browser tests
```

### Main tables

| Table | Holds |
| --- | --- |
| `users`, `sessions`, `email_tokens` | Accounts, sign-ins, confirmation and reset links |
| `profiles`, `profile_seeks` | Public details, location, the genders each person wants to meet, and private preferences for suggestions |
| `tags`, `profile_tags`, `photos` | Shared tags and pictures |
| `visits`, `squishes`, `blocks`, `reports`, `mutes` | What people do on each other's profiles. A mute is left by taking back a squish |
| `messages`, `notifications` | Chat and alerts, with their read state |
| `places` | Cities and neighbourhoods for manual location, from GeoNames (CC BY 4.0) |
| `oauth_accounts`, `oauth_signups` | Bonus: which account at 42 or Google opens which account here, and new people who still have to choose a username |
| `dates` | Bonus: who proposed what to whom, when, and in which time zone |

A match isn't stored: it exists when there is a squish in both directions, so the two can never disagree.

### One path for everything between two people

Every visit, squish, block, report and message goes through the same transaction, `Act` in [relations.go](internal/adapter/postgres/relations.go):

1. Lock the two profiles, always in the same order, so that two actions at once wait for each other instead of missing a match.
2. Read the relation: who squished, blocked, muted or reported whom.
3. Ask the domain what the action changes. The rules in [relation.go](internal/domain/relation.go) are plain functions without a database.
4. Store everything, including the notification. Only after the commit do the open pages hear about it.

The WebSocket only carries news from the server to the page. Pages change things over HTTP, where sign-in, CSRF, rate limits and validation already apply.

## How matching works

1. **Compatible.** Each person's gender must be among those the other wants to meet. Someone who hasn't chosen is open to everyone, which is the subject's "bisexual by default".
2. **Available.** Blocked users, in either direction, and incomplete profiles are left out. So are people you have already squished.
3. **Near first.** Profiles are grouped by distance: up to 10 km, 50 km, 100 km, then further away.
4. **Best in each group.** Within a group, they are ordered by this score:

```
score = 0.4 × closeness + 0.4 × common tags + 0.2 × fame

closeness   = 1 / (1 + km / 25)
common tags = min(shared tags, 5) / 5
fame        = fame rating / 100
```

The database decides who you can see: the first two rules are one hand-written query. Scores, filters and order are plain functions in [matching.go](internal/domain/matching.go), so each formula exists once and has tests.

Distances go from your position to the middle of the other person's area, which is public anyway. Measuring to their exact position would let someone search from many places and work out where they live.

Saved preferences for age and distance only fill in the filters of the suggestions. They work in one direction: they narrow your list, and hide you from nobody.

### Fame rating

A public number from 0 to 100: how many of the people who visited a profile also squished it.

```
fame = 100 × (squishers + 2) / (visitors + 10)
```

Each person counts once. The added numbers start everyone at 20 and stop a single visit from giving an extreme score. Unsquishing lowers it again.

## Security and privacy

| Risk | Protection |
| --- | --- |
| Stolen passwords | Argon2id with a salt per user. Common passwords and dictionary words in several languages are refused |
| SQL injection | Bound parameters only. Sort columns come from a fixed list |
| HTML or script injection | React escapes all output, raw HTML is never used, and a strict Content Security Policy backs this up |
| Harmful uploads | The real file content is checked, then the image is decoded and re-encoded. Originals are never stored |
| Forged requests | `SameSite` cookies and an origin check on every change, plus a CSRF token once signed in |
| Stolen sessions or links | Random tokens, stored only as hashes. They expire, and a password reset ends every session |
| Guessing | Rate limits on sign-in, registration, email, messages and uploads |
| Learning who has an account | Password resets and registrations with a known email get the same answer as any other. Only the owner is told, by email |

A dating profile reveals sexual orientation and location, so:

- GPS is used only after a clear yes, and the choice can be withdrawn.
- Other people see a distance and an area, never coordinates.
- Location data inside uploaded pictures is removed.
- The map is a separate choice, off by default. It shows people at a fixed random distance from the middle of their area, which is public, and never starts from their position. OpenStreetMap draws it, so its servers see the address of whoever looks and the area they look at. The page says so.
- Email addresses are never shown to other users.

## Design

Everything follows the hand-painted animation at the top of this page. While `mise run dev` is running, <http://localhost:5173/design> shows every component; the finished site doesn't include that page. It is also the story of the app:

| In the painting | In the app |
| --- | --- |
| Two mochi arrive from opposite sides | Landing page, you on the left and someone new on the right |
| They land and bounce | Squish button, loading |
| They look at each other with big shiny eyes | They squished you |
| They press together into a heart | It's a match |
| The name is written around the heart | Logo |
| The stitches down the middle of the heart | Chat, dates, everything shared by two people |
| The animation plays backwards | The match ends |

| Colour | Value | Use |
| --- | --- | --- |
| Cream | `#FBF3E4` | Background |
| Ink | `#33232B` | Text |
| Matcha | `#A6F1AC` | You: your messages, main buttons |
| Matcha line | `#51FF5F` | Brush outline |
| Matcha deep | `#2C6E3A` | Links, focus, online |
| Sakura | `#E8A9C8` | The other person: their messages, squishes |
| Sakura line | `#DD71A6` | Brush outline, cheeks |
| Sakura deep | `#A83268` | Unread, errors, destructive actions |

Green and pink mean *you* and *them*, never a gender. The site is cream, like rice flour under the mochi, works on phones, and shows still pictures to people who ask their system for less motion. The full rules are in [CLAUDE.md](CLAUDE.md#design).

## Roadmap

A box is ticked only when the feature works and is tested.

### Mandatory

- [x] **1. Foundations:** Docker, Go server, React client, database migrations, error handling, test setup
- [x] **2. Design system:** tokens, painted assets, header, main section, footer, basic components
- [x] **3. Accounts:** registration, email confirmation, sign-in, reset, sign-out
- [x] **4. Profile:** details, tags, pictures, location by consent or by hand
- [x] **5. Demo data:** 600 profiles
- [x] **6. Browsing and search:** matching, sorting, filters
- [x] **7. Profile view:** visits, squishes, fame, online status, reports, blocks
- [x] **8. Notifications:** all five, in real time
- [x] **9. Chat:** between matches, in real time
- [x] **10. Mandatory review:** security, phones, Chrome and Firefox, clean console, full subject checklist

### Bonus

- [x] **11. Sign in with 42 and Google**
- [x] **12. Photo gallery and editing**
- [x] **13. Map**
- [x] **14. Video and audio calls**
- [x] **15. Dates**

### Extras

- [x] **16. Typing in chat**
- [x] **17. Saved preferences**
- [x] **18. Italian**
- [x] **19. Ideas to break the ice**

## Credits

Logo, characters and animation painted by the author of this project. Fonts: [Mali](https://github.com/cadsondemak/Mali) and [Nunito](https://github.com/googlefonts/nunito), both under the SIL Open Font License. Cities and neighbourhoods come from [GeoNames](https://www.geonames.org), under [CC BY 4.0](https://creativecommons.org/licenses/by/4.0/); [SOURCES.md](internal/platform/placedata/SOURCES.md) says what we changed. The sources of the list of common words are in [SOURCES.md](internal/platform/wordlist/SOURCES.md).
