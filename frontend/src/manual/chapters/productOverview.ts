// User manual chapter: Product Overview page.
const content = `
# Product Overview

The **Overview** page is the project's landing page, first under **Plan**.
It says what the product is and where the project stands: the product's
definition, metrics, constraints, personas and needs on the left, and on the
right the project's figures, what needs you and its latest activity. On a
phone, where the project stands comes first.

## Cover photo

A project can have a cover photo, shown across the top of its Overview and
beside the project in **All projects**. Before there is one, a slim box at
the top of the page offers **Add a cover photo**; choose a PNG, JPEG, GIF or
WebP image. A large photo is scaled down in your browser before it is
saved, and a file over 5 MB is refused. Once there is a cover, it runs
across the whole page, with the project's four figures (**traced**,
**verified**, **failing** and **suspect**) along its foot, so the panels
beside the definition start higher up. **Change cover** in the photo's top
corner replaces it and **Remove** takes it away; the figures then go back
to the top of their column. Anyone who can see the project sees its cover;
changing it takes an editor.

![A project's Overview: the cover photo, the four figures, Part of, and Needs you.](/manual-images/product-overview/overview.webp)

You can also have a cover made for you. Ask the **V&V Assistant** for one
("draw a cover for this project") and it draws a picture of the product or
its setting into a **Cover photo** card, which shows the picture; **Set as
cover** sets it. The assistant draws it itself, on your own runner, so there
is no image service to set up and nothing extra to pay. Ask again for a
different picture, or ask it to remove the cover. Agents, and AI apps you
connect to the workspace, can draw, set or remove a cover with their OpenV
tools in the same way.

A drawn cover is an illustration. For a photo-like picture, a workspace
admin can add the workspace's OpenAI API key under **Workspace settings**,
**AI providers**; the assistant then offers a photo card when you ask for a
photo, made by OpenAI's image model and paid for with that key. A workspace
can generate a limited number of photos an hour.

## Where the project sits

At the top of the page, **Part of** names the project this one belongs
under, and **Child projects** links to the projects that belong under it. A
subsystem or supplier project sits under the system it is part of: its
requirements can then *refine* the parent's, and the parent's V&V rolls
those refinements up. Choose another project under **Part of** to move it,
or **No parent** to make it top-level. A project cannot go under itself or
under one of its own children. This used to be set in project settings.

## Where the project stands

Four tiles give the share of requirements **traced** and **verified**, how
many tests are **failing** and how many links are **suspect**; each opens the
page behind its number. **Needs you** lists what waits on the team: reviews,
suspect links, test runs in progress, failing tests, unread comments and the
changes agents have proposed (see *Home* in the project pages chapter for
each kind of line). **Recent activity** shows the newest events, and **Full
history** opens the **Activity** page.

## Product definition

Three fields, editable in place with **Edit**; beside it is the way into the
guided definition (labeled *Start*, *Resume* or *Modify guided definition*
depending on where the project is):

- **Vision** — what the world looks like once this product succeeds.
- **Problem statement** — what problem, for whom, and why now.
- **Target users** — the primary users and buyers.

![The product definition with Start guided definition and Edit, and the success metrics under it.](/manual-images/product-overview/definition.webp)

Step 1 of the guided wizard reads and writes the same fields, so the wizard
and the overview always agree.

## Success metrics

A table of metrics with **target**, **current** value, and **unit** — e.g.
"Weekly active users, target 500". Add rows with **+ Add metric** and press
**Save metrics**.

## Constraints

Named constraints with descriptions (regulatory limits, budget, platform
requirements…). **+ Add constraint**, then **Save constraints**.

## Personas & user needs

Two cards summarizing the project's *persona* and *user-need* artifacts —
usually created by the guided wizard (which links each need to its persona).
Click **View in Requirements** to see and edit them as artifacts.

![① View in Requirements, under the personas and under the user needs.](/manual-images/product-overview/view-in-requirements.webp)

## User interviews

Create and manage AI-led stakeholder interviews from here — see the
*Interviews* chapter for the full flow.
`;

export default content;
