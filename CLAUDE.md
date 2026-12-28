# Matchy

42 school project "Web Matcha": a dating website. `en.subject.pdf` (v6.2) is the source of truth. `README.md` has the features, stack, layout, matching formulas and roadmap; update it when any of those change.

The interface says **Matchy**, as in the painted logo. The folder is `matchi` and the subject says Matcha: don't show either to users.

## Working together

- Scope is the full mandatory part plus all five bonuses. Don't start a bonus until roadmap step 10 is done: bonuses aren't graded otherwise.
- Build in small steps, following the README roadmap. Explain the key idea and trade-offs of each step: the user has to defend this code at peer evaluation.
- Ask before adding a dependency or changing a decision recorded here or in the README.
- Tick a roadmap item only when it works and is tested. Keep the README status line true.

## Hard rules from the subject

Breaking one of these can fail the project. A security breach scores 0.

- No ORM, query builder, validation library or account manager (no GORM, ent, squirrel, go-playground/validator, goth, Zod, Auth.js). SQL, validation, sessions and OAuth are our own code.
- No unhandled errors, warnings or stack traces, on the server or in the browser console. Expected errors return the right HTTP status and a readable message.
- Never store plain-text passwords. Never build SQL from strings. Never render user input as HTML. Never keep an upload that hasn't been checked.
- All secrets live in `.env`, which git ignores. Commit `.env.example` without real values. Check `.gitignore` before the first commit.
- At least 500 distinct profiles in the database at evaluation. The seed makes 600.
- Every page has a header, a main section and a footer, and works on a phone.
- Latest Chrome and Firefox both work.
- Chat and notifications arrive within 10 seconds. Unread counts and sign-out are reachable from every page.
- GPS only with explicit consent. Never fall back to locating someone by IP or any other silent method.

## Architecture

- Hexagonal, like the user's `homici-be`. `internal/domain` imports only the standard library, without `net/http` or SQL. `internal/usecase` knows the domain and its ports. Adapters implement the ports, and `cmd/api` wires everything. Enforce this with `depguard` in `.golangci.yml`.
- Add a port only for something outside the process (database, mail, files) or that tests must control (clock, randomness). Keep interfaces small: every layer has to be explained at the evaluation.
- HTTP and WebSocket handlers parse input and call a use case. Rules live in `domain` and `usecase`. Only `internal/adapter/postgres` contains SQL.
- The server validates everything, and its answer is final. Errors name the field, and the client shows them there. Checks in the client are only for quicker feedback.
- Go and TypeScript share no types. When a response changes, change `web/src/api` in the same step; browser tests cover the pair.
- WebSocket delivers, PostgreSQL remembers. Save first, then send. The client reconnects by itself with growing, slightly random delays, then reloads its state over HTTP, so a missed event loses nothing.
- Each socket has one goroutine that writes, a bounded queue, a read limit and a ping. Close a client that can't keep up: it must never block the hub or other users.
- Two events are never stored, because they mean nothing a moment later: steps of a call, and typing. `isPassing` in `web/src/api/live.ts` names them, so that pages don't reload for them.
- A panic in a request or a socket is caught, logged and answered with a 500. It must never stop the server.
- An applied migration is never edited. Add a new one. The server refuses to start when a migration is missing; it never applies them itself.
- Handlers return errors. An expected failure is a `domain.Error`, whose message goes to the user; `respond.go` turns its kind into a status. Any other error is logged and answered with a plain 500. Never put internal details in a `domain.Error`.
- Read request bodies with `readJSON` only. The log names routes, never full addresses.
- Places are data in `internal/platform/placedata`, loaded by the `migrate` command. The server makes no request to a geocoding service, so no position leaves it.
- SQL decides who may be seen (`candidateColumns` and `Candidates` in `people.go`). `domain/matching.go` scores, filters and sorts them. Don't repeat a formula in SQL.
- `cmd/seed` gives the same people every time, and only adds what is missing. When a step adds data worth showing, extend it. Its portraits are written by `mise run art`.
- Each card of the profile page saves its own part, and every change answers with the whole profile.
- In the client, call the server through `web/src/api/client.ts` only. It turns every failure into an `ApiError` with a message fit to show.
- Changes that affect several tables (squish and its notification, block and what it ends) run in one transaction, and events are sent only after it commits.
- Everything between two people goes through `People.Act` in `postgres/relations.go`: it locks the pair, reads the relation, asks a pure function in `domain/relation.go`, stores the outcome. Add new actions there.
- The WebSocket only sends to the page. The page sends over HTTP, where every check already is.
- Events carry news, not state: pages reload counts and lists over HTTP. The hub encodes with `httpapi.EncodeEvent`.
- One place decides whether two users may interact, `Relation.MayMeet` and `Relation.MayTalk`: neither has blocked the other, and for chat, calls and dates, they are a match. Call it on every message and signal, not only when a page opens.
- `GET /api/session` returns 200 with `null` when signed out. A 401 there would print an error in the console on every public page.

## Rules of the app

From the subject:

- Sign-in uses the username, not the email. An unconfirmed account can't sign in.
- A user needs a complete profile and a location before browsing.
- Without a profile picture, a user can't squish anyone.
- Up to 5 pictures, one of them the profile picture.
- Matching works both ways: a heterosexual woman sees only men who want to meet women.
- Unsquishing stops later notifications from that user and closes the chat. Ending a match notifies the other person.
- A blocked user disappears from suggestions and search, causes no notifications and can't chat.
- A profile page shows everything except email and password.

Our interpretation, where the subject is silent:

- "Like" is a **squish** and a mutual one is a **match**, everywhere: interface, code and database.
- Gender is woman, man or non-binary. "Who do you want to meet" is any set of those; empty means everyone.
- A match is derived from two squishes, never stored.
- Notifications from someone you unsquished stay off until you squish them again. Someone you never squished can still notify you.
- Blocking works in both directions and removes the squishes. Unblocking doesn't bring them back.
- The blocked person isn't told: they get the same 404 as for a profile that doesn't exist.
- After a match ends, the messages are kept but hidden. A new match shows them again.
- Every profile view is recorded. While a view notification is unread, another view by the same person refreshes it instead of adding one.
- Squishing from a list counts as a visit too, or fame could exceed 100.
- Fame counts distinct people. Block pairs are left out. Reports never change it, so it can't be attacked with false reports.
- A user can report a profile once. A report is only recorded: it doesn't block or hide anyone.
- Online means at least one open socket. Last visit is saved when the last one closes, after a short grace period, so a page reload doesn't flicker.
- Only the person who didn't complete a match gets a notification about it. The other sees it at once.
- While any notification is unread, the same news from the same person refreshes it. Blocking deletes the notifications between the two.
- Saved preferences (ages, distance) are private and one-directional: they are where the owner's suggestions start, and hide nobody from anyone else. The address of the page wins over them, and an empty value in it means no limit. Search and map ignore them.
- Ideas to break the ice appear only before the first message, from tags in common. Choosing one writes it in the input and never sends it.
- Suggestions leave out people already squished. Search includes them.
- A complete profile has a gender, a biography, at least one tag and a location. A picture isn't required: without one you can browse, but not squish.
- The profile picture is the first one. Removing it promotes the next.
- At most 10 tags, 500 characters of biography. Tags are stored in lowercase without `#`, so `#Vegan` and `vegan` are the same.
- A GPS position is rounded to about 100 metres before it is saved, and linked to the nearest place for its name. Choosing a place by hand or removing the location withdraws the consent.
- Users must be 18 or older, checked at registration. The date of birth is private, the age is public.
- Registering again with an email that was never confirmed replaces that account. Accounts nobody confirms are deleted after 7 days, so a typo doesn't keep a username forever.
- Confirmation links work for 24 hours, reset links for 1 hour, sessions for 30 days. A new link ends the previous one. A password reset also confirms the email, because it proves the same thing.

## Security

- Passwords: `argon2id` from `golang.org/x/crypto/argon2`, with the parameters stored next to the hash. Before checking the dictionary, lowercase the password, remove accents, undo common letter swaps (`0` for `o`) and strip digits and symbols from the ends. The word lists are files in the repository, in several languages.
- Sessions: random token in an `HttpOnly`, `SameSite=Lax` cookie, `Secure` on HTTPS. Only its hash is stored. No JWT and nothing in `localStorage`, so signing out really ends the session.
- Every request that changes something needs a matching `Origin` (`BASE_URL`) and, once there is a session cookie, the CSRF token. The token is derived from the session token and comes with `GET /api/session`. The WebSocket handshake checks the session and `Origin`; signing out disconnects that session's sockets. A wrong `Origin` gets a 403. Without a session the socket opens and closes at once with code 4401, because a 401 there would print an error in the console.
- Rate limits are in `internal/adapter/httpapi/accounts.go`, in memory. They use the address of the connection and ignore `X-Forwarded-For`: behind a proxy, everyone would share one limit until that is handled.
- PostgreSQL refuses text with a null character. Validate text before a query, or it becomes a 500.
- Emailed tokens work once, expire and are stored hashed. They follow the `#` of the address, which browsers don't send, so they never reach a log. Opening the link shows a button, and the button uses the token, because mail scanners open links.
- A new email address needs the current password and takes effect only once confirmed. The old address is told. A password reset ends every session.
- Sign-in and password reset don't reveal whether an account exists. Registration can say a username is taken; if the email is taken, tell its owner by email instead.
- `ORDER BY` comes from a fixed map of allowed columns. Escape `%` and `_` in `LIKE`.
- Uploads: accept JPEG, PNG and WebP, by an explicit list in `photos.go`: any imported package can teach Go's decoder more formats. The picture is the raw request body, not a multipart form. Limit the bytes, read the dimensions with `image.DecodeConfig` and refuse huge ones before decoding, then re-encode to JPEG. Go ignores EXIF: apply the orientation first, or phone photos end up sideways. Re-encoding drops all metadata, which can contain GPS. Random file names, stored outside the public folder, served by a route that checks access.
- Never send another user's coordinates, email, date of birth or session data, even if the page wouldn't show them. Round distances to whole kilometres. Write each response's fields explicitly; never return a database row.
- Measure distances to the middle of the other person's place, never to their stored position: searching from many places would otherwise reveal it.
- Never log passwords, tokens, messages or coordinates.

## Design

`Untitled_Artwork.gif`, painted by the user, is the source for the look, together with the portraits in `Untitled_Artwork 2.png`. Its separate frames are in `art/frames`. When something isn't covered here, look at its frames, not at other dating apps. `download.png` is someone else's picture, kept only as a reference: don't copy from it or ship it.

### The animation

2056×1640, 48 frames, 140 ms each, 6.7 s in a loop. Frames 1–23 tell the story, 24 and 25 hold on the last one, and 26–47 play it backwards.

| Frames | What happens | Use |
| --- | --- | --- |
| 1–3 | Green enters from the left, pink from the right | Landing page |
| 4–5 | They land and flatten, eyes shut or heart-shaped | Squish button, loading |
| 6–9 | They jump towards each other, eyes growing, stars in them | Incoming squish, empty states |
| 10–13 | They touch, stretch and lose their faces | Match animation |
| 14–15 | A plain two-colour heart | Match badge, favicon |
| 16–21 | `mat`, then `chy`, is written around the heart. The y ends in a long loop | Logo reveal |
| 22–23 | Green and pink stitches join the two halves | Logo at rest, anything shared by a match |
| 26–47 | Everything in reverse | Match ended |

### Colours

The two fills and two line colours are the exact paint values from the Procreate file. The GIF shows slightly different, dithered shades: ignore those. The surfaces and text colours are ours.

| Token | Value | Use |
| --- | --- | --- |
| `--cream` | `#FBF3E4` | Page, header |
| `--cream-raised` | `#FFFCF5` | Cards, inputs, outlined buttons |
| `--cream-high` | `#F3E7D3` | Menus, dialogs, hover, base of a card |
| `--matcha` | `#A6F1AC` | You: main buttons, your messages, left side |
| `--matcha-line` | `#51FF5F` | Brush outline only |
| `--matcha-deep` | `#2C6E3A` | Links, focus ring, online, chosen or good state |
| `--sakura` | `#E8A9C8` | Them: squish, their messages, right side |
| `--sakura-line` | `#DD71A6` | Brush outline, cheeks, decorative borders |
| `--sakura-deep` | `#A83268` | Unread, errors, destructive actions |
| `--ink` | `#33232B` | Text |
| `--ink-dim` | `#6E5862` | Secondary text |

- Text is `--ink`, `--ink-dim`, `--matcha-deep` or `--sakura-deep`: these pass WCAG AA on all three surfaces. The four paint colours are too pale on cream for words, focus or state. Text on a green or pink fill is `--ink`, never white.
- Green and pink are *you* and *them*. They never stand for genders, including on the map, in filters and in default portraits.
- Green and pink barely differ in brightness (1.4:1), so colour alone never carries meaning. Add a word, a shape or a position.
- There is no red. Errors and destructive actions use `--sakura-deep` with an icon and clear words.
- Cream only, no dark theme: the user found the black of the painting too heavy for the interface. No gradients, glass effects, glows or blurred drop shadows: everything is flat colour.

### Shapes and lines

- **Mochi blobs:** soft, uneven, wider at the bottom, never perfect circles. Draw a few fixed blob shapes and reuse them for portraits, badges and main buttons. Cards and inputs keep simple large corners, so text stays easy to read. A card is `dough`: it rests on a flat base in `--cream-high`.
- **Brush line:** a pale stroke with the bright line colour along its upper outer edge, as in the letters. Round ends, slightly uneven. Use it for icons, underlines and dividers.
- **Faces:** black eyes with white shine, two cheek patches in the line colour, sprouts on top, no mouth. Eyes carry the mood: shut, hearts, wide, stars.
- **Ticks:** two or three short strokes beside something, in the other half's colour. They mean "new", so use them only for unread items and fresh matches.
- **Stitches:** the zigzag seam. Only for things that belong to a match: chat header, a planned date, a call.
- **Loop:** the tail of the y. At most once per page, under a main title.
- You are on the left and the other person on the right wherever both appear, except in chat, where your messages are on the right as people expect.

### Type

- The lettering of the logo is a drawing: use the painted logo, never a font that imitates it. Its alt text is "Matchy".
- Tailwind holds the tokens above as its theme, with its default colours removed so nothing off-palette slips in. Painted shapes, brush lines and animations are CSS in `web/src/mochi`, not long class lists.
- Reuse what is in `web/src/components` and `web/src/mochi` before adding anything. Add new parts to `web/src/pages/Design.tsx`, which exists only in development at `/design`.
- Headings: Mali. Everything else: Nunito. Both are open-licensed and served by us, not by Google. Mali is our repaired copy in `web/src/styles/fonts`: the published file makes Firefox log a warning on every page. Only weight 700 is included.
- Sentence case. Short, warm, plain words. The mochi can be playful; errors, consent, blocking and reporting are always serious and clear.

### Motion

- Movement is squash and stretch: things flatten when they land and stretch when they leave. Animate `transform` and `opacity` only.
- The full match animation plays once, when a match happens, and can be skipped. Small reactions take under 300 ms.
- `Story` plays the full animation, forwards or backwards, and already respects reduced motion. Show what happened in words next to it, and let people move on before it ends.
- Never loop the full animation in the interface. Loading may repeat the short bounce from frames 4–5.
- With `prefers-reduced-motion`, show frame 23 for the logo and frame 14 for a match, without movement.

### Assets

- Don't ship the GIF in the app: it is 2.3 MB, and its background is opaque and made of four near-black shades in alternating lines. It would show as a box on any surface.
- Use `art/frames/frame-01.png` to `frame-23.png`: the original layers with real transparency, numbered like the GIF frames. All share the full 2056×1640 canvas, so they line up when animated.
- The frames were decoded from `Untitled_Artwork.procreate`, which the user keeps outside the project. Treat them as masters: never edit them. `art/export` cuts, resizes and tidies the versions the app uses. After changing it, run `mise run art`; never edit its output by hand.
- Both mochi are on the same layer, but in frames 2–9 they don't touch and can be cropped apart. Each part of the logo appears one frame at a time, in frames 16–23.
- Frame 0 of the GIF is a leftover palette square, not part of the story. It isn't exported.
- `Untitled_Artwork 2.png`, also painted by the user, has ten round mochi in ten colours. Use them as portraits: for profiles without a picture, and for the demo profiles, varying the portrait, tilt and background. `art/export` cuts them out of their opaque background.
- The ten colours belong to portraits only. The interface keeps the palette above, and a portrait's colour never stands for a gender.
- Don't redraw or "improve" the characters or the logo without asking. New poses need the user's approval.
- Keep `Untitled_Artwork.gif` and `Untitled_Artwork 2.png` unchanged at the project root: the README uses the first, `art/export` the second.

## Languages

- The interface, error messages and emails exist in English and Italian. The English text in the code is the key; `web/src/i18n/italian.ts` and `internal/platform/translate/italian.go` hold the Italian. There is no library.
- In the client, every text goes through `t`, or `rich` when a link or bold text is inside. A missing translation doesn't compile, and ESLint finds texts without `t`.
- The Go code writes plain English. `writeError` and the mailer translate at the edge, so `domain` and `usecase` know nothing about it. A test finds sentences without a translation: start messages for people with a capital, and logs with a small letter.
- The language is the `matchy_language` cookie, or else the first language of the browser that we speak. `language.go` and `language.ts` must follow the same steps. Choosing a language loads the page again, so a text may be a constant.
- Emails use the language of the request that caused them. Nothing about the language is stored in the database.
- Italian says "tu" and never assumes a gender: "Ti diamo il benvenuto", not "Benvenuto". Squish and match aren't translated.
- Tags, biographies and names of places aren't translated.

## Bonus notes

- **OAuth:** 42 and Google only. Authorization code flow with `state`, plus PKCE where the provider supports it. Never link to an existing account just because the email matches: the user signs in first, then links it in settings. A new user still chooses a username and completes the profile.
  - The state of a sign-in is in the short-lived `matchy_oauth` cookie. Someone new gets a token in `/welcome#token` and has no account until they finish that page.
  - Such an account may have no password. Never let the last way in be removed.
  - `e2e/forty-two.ts` plays 42 in the browser tests. `OAUTH_42_URL` exists only for that.
- **Gallery:** the browser sends crop, rotation and filter as numbers and the server validates and applies them in Go. Dragging always has a button alternative for keyboards and phones.
  - The order is turn, crop, filter. The filter matrices are in `photos/edit.go` and `profile/edit.ts`; a client test compares them.
  - An edited picture gets a new id and the old file is deleted.
- **Map:** separate consent from GPS, off by default. Shift each point by a fixed random offset saved per user: a new offset each time could be averaged away. The shift starts from the middle of the person's place, never from their position: someone who chose a place by hand would reveal their shift, and with it a later GPS position. `Candidate.OnMap` is the only place where coordinates of others leave the server. Blocks and preferences apply here too. Map tiles come from another host, so allow only that host in the CSP, and show its attribution. The map is our own code in `web/src/pages/map`, without a library. OpenStreetMap refuses requests without a `Referer`, so its tiles set `referrerPolicy="origin"`. Browser tests answer for the tile server themselves.
- **Calls:** WebRTC between the two browsers, with our WebSocket only for signalling. Relay a signal only between matches, and end the call if the match ends. Ask for camera and microphone when a call starts or is accepted, never earlier. A direct call shows each side's IP address to the other: say so before the first call.
  - `web/src/calls/engine.ts` holds the whole call and knows nothing about the page. The steps are ring, accept (with an offer), answer; decline, busy and end finish it. Descriptions are sent complete, not address by address, because a burst could fill the bounded queue of a socket.
  - The server ends a call itself when a match ends. Signals are never stored or logged.
  - Without `TURN_URL` there is no relay and no STUN server, so calls work only when both browsers can reach each other, as in one network. Don't add a public STUN server: it would learn everyone's address.
- **Dates:** proposed, accepted, declined or cancelled. Changing the time or place needs a new yes. Store times in UTC with the time zone of the place. If the match ends, its future dates are cancelled.
  - The browser sends what the clock at the place shows and the time zone; `domain.NewDate` turns that into UTC.
  - Every answer carries the revision it is about. A yes to an older version is refused with a 409.

## Testing

- `mise run test`, `mise run lint` and `mise run e2e` must all pass before a step is done.
- `pgtest.New(t)` gives a test its own empty database. Browser tests use `matchy_e2e`, created again on each run.
- The browser tests' database is seeded. `complete()` in `people.ts` fills in a profile without the forms.
- Browser tests read real emails from the mail catcher, with the helpers in `e2e/tests/people.ts`.
- The `other` fixture is a second person in their own browser, with the same console check.
- Chrome prints every 4xx answer in the console, and a page can't prevent that. Avoid needless ones with checks in the form. Tests that provoke one set `refusalsExpected`.
- Browser tests import `test` from `e2e/tests/test.ts`, which fails on console errors and warnings.
- Test against a real PostgreSQL database, not mocks: the queries are what is being graded.
- Matching, fame and validation are pure functions in `domain`: test them with tables of cases. Run Go tests with `-race`.
- Each rule above has a test, including the refusals: no picture, blocked, no longer matched, someone else's picture.
- Keep a security suite: SQL injection, script injection, forged requests, disguised uploads, other users' data, private fields in responses.
- Browser tests run in Chrome and Firefox, at phone and desktop width, and fail on any console error. Two browsers at once cover squish, match, chat and unsquish.
- Look at a screenshot next to the painting before calling a page done.
