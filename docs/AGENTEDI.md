# TASK — Glass Inspired Frontend Refresh (Student Level)

Context:

This is an existing Go project (Groupie Tracker).

The backend already works.

Do NOT modify:

* Go handlers
* routes
* API calls
* models
* templates logic
* server behavior

Work ONLY on:

static/css/
static/js/
small HTML class additions only if absolutely necessary

Goal:

Experiment with a modern glass-inspired visual style.

NOT full liquid glass.

NOT Apple clone.

Keep the original structure and functionality.

The website must still feel simple and student-level.

---

DESIGN DIRECTION

Current site problems:

* feels too flat
* cards look static
* little visual hierarchy
* homepage feels repetitive

Desired feeling:

dark
clean
soft
glass inspired
minimal
readable

Reference ideas:

* transparent cards
* soft blur
* subtle glow
* smooth hover

NOT futuristic.

---

CSS RULES

Maximum:

+80 new lines

Do NOT rewrite entire CSS.

Modify existing classes.

Prefer editing:

body
.artists-grid
.card
.card:hover
.card img
.artist-hero
.category-btn

Use:

backdrop-filter
rgba
border radius
box shadow
opacity
transform

Avoid:

position absolute
complex animations
multiple keyframes
custom cursor
heavy gradients
glass over glass

Cards should:

keep equal height

not break when artist names wrap

keep readable text

Do NOT make images crop badly.

---

JS RULES

Maximum:

+20 lines

JS must stay optional.

Allowed ideas:

small fade-in

loading state

smooth section update

Do NOT add:

libraries

frameworks

state management

complex DOM logic

Do NOT rewrite existing JS.

---

RESPONSIVENESS

Keep mobile working.

Do not break:

desktop
tablet
mobile

Cards must still align correctly.

---

STUDENT LEVEL REQUIREMENT

Write CSS and JS as if explaining to a beginner.

Avoid advanced selectors.

Use comments only above major blocks.

Example:

/* Glass card */
/* Makes cards softer without changing layout */

Keep code readable for audit.

---

IMPORTANT

Preserve current visual identity.

Improve only:

card appearance

spacing

hover

hero section

Do not redesign everything.

---

OUTPUT FORMAT

1.

Explain visual decisions first

2.

Show changed files

3.

Apply changes

4.

Explain each modified block

5.

Stop

Do NOT continue redesign automatically.

---

COMMITS

Create small commits.

Examples:

style: add glass inspired cards

style: improve card spacing

style: polish hover interactions


---

TOKEN / CONTEXT MANAGEMENT

Work incrementally.

Do NOT redesign the whole frontend at once.

Analyze existing files first.

Only modify the minimum number of CSS and JS blocks needed.

Avoid generating large replacements of existing files.

Prefer:

small edits

reuse existing classes

edit existing selectors

minimal HTML changes

Do NOT duplicate styles.

Do NOT generate alternative versions.

Keep reasoning short and implementation focused.

If multiple visual ideas exist:

choose one simple direction and implement only that.

Do not continue automatically after completing the first iteration.

Stop and summarize changes.

Target:

CSS changes ≤ 80 lines

JS changes ≤ 20 lines

Maximum:

1 visual pass

1 explanation pass

Preserve context and avoid unnecessary token usage.
