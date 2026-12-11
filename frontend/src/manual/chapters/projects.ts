// User manual chapter: Projects & members.
const content = `
# Projects & members

A **project** holds everything for one product or system: its requirements
artifacts, traceability links, board, agents, runs, interviews, and V&V data.

## The Projects page

When you sign in, OpenV opens **Home**: the Projects page of the active
workspace, which brings everything in it together. **Home** is at the top
of the rail on every page.

![Home: what needs you, the workspace's activity, and its projects with their parents and children.](/manual-images/projects/projects-page.webp)

- Along the top are the workspace's figures: how many artifacts its projects
  hold, the share of their requirements that are **traced** (a test case
  verifies them) and **verified**, and how many test cases fail.
- **Needs you** lists what waits on you across every project, each line
  naming its project: artifacts in review to approve, suspect links to
  confirm, test runs in progress, failing test cases and comments you have
  not read (never your own).
  Click a line to open the artifact it names (for a link, the artifact the
  link starts from). The button on the right says what it does: **Review**
  and **Open** open the artifact, **Continue** the test run. A suspect link
  has two buttons instead: **✓** confirms that the link still holds, and
  **✗** removes the link once you confirm it. Either way the line leaves the
  list there and then. A comment has **Mark read**, which takes every
  unread comment on that artifact off the list without opening it, and
  **Mark all read**, in the panel's header, clears every comment at once.
  Each leaves a line saying what was marked, with **Undo** to put it back.
  **Review all**, in the panel's header, opens the review queue of the
  project with the most waiting.
- **Activity** shows the newest events across the workspace's projects, who
  did what to which artifact. Click an event to open what it is about: the
  artifact, a link's source artifact, the board, the agent run, the test
  run, the baseline, or a comment with its notes open. An artifact archived
  since is still named, with **(archived)** after it, and opens read-only
  from its history, where **Reinstate** brings it back. A removed link opens the artifact it came from as it
  was while it still had that link, so you can see what was there. When agents have proposed
  changes, a card below it counts the proposals waiting.
- **Projects**, below them, is where you pick a project, and **+ New
  project** in its header starts one. Each row shows the project's name and
  how many artifacts it holds, a one-line description, and two bars: the
  share of its requirements that are traced (a test case or a manual
  verification stands behind them) and the share verified (their tests
  pass, or they are verified by hand). A project with no requirements yet
  says so instead. Once any project has a cover photo (added on its
  **Overview**), each row shows its project's photo on the left, as tall
  as the row, with the rest of the row beside it; a project with no photo
  shows its initial there, so the rows line up. In the older card layout
  the photo runs across the top of the card.
  The project you opened last is marked with a blue edge.
  A project that has a parent (set on its **Overview**) is listed under
  it, indented, and the arrow before a parent's name folds its children
  away; the fold is remembered in this browser.
  The **⋯** button at the end of a row opens its actions by name:

| Action | What it does |
| --- | --- |
| **New child project** | start a project under this one: the form opens with this project as its parent |
| **Edit project** | rename it or change the description |
| **Download** | opens the download wizard (format, sections, attachments) |
| **Save as template** | snapshot this project as a reusable template |
| **Delete project** | removes the project and all its artifacts |

![① The ⋯ button at the end of a project's row opens its actions; ② Download opens the download wizard.](/manual-images/projects/row-actions.webp)

A workspace with no activity yet shows no Activity panel: **Needs you**
takes the width until there is something to report.

Click anywhere else on the row to open the project.

On a computer or tablet, Home fits the window: the page itself does not
scroll. **Needs you**, **Activity** and **Projects** share the height below
the figures, and each scrolls on its own when it has more than fits, so
**Needs you** lists everything waiting rather than the first few. A very
short window, or a form open below the list, scrolls the page as before.

## Creating a project

Click **+ New Project**. **Parent project** places the new project in the hierarchy: leave it at *None* for a top-level project, or choose the project it belongs under. **New child project**, in a project's **⋯** menu, opens the form with that project already chosen. The form then offers a **Project Type**:

- **Blank Project** — start empty; enter a name and optional description.
- **Templates** — start from a template you previously saved with ⧉.
- **Examples** — start from a bundled example project (when the server ships
  any), useful for exploring the product with realistic data.
- **🎲 Random product (for testing)** — start from a made-up product, when
  what you want is something to try OpenV on rather than your real work.

![① + New Project and ② ↑ Import Project, under the projects on Home.](/manual-images/projects/new-project-button.webp)

![The New Project form: a parent, a starting point, a name and a description.](/manual-images/projects/new-project.webp)

Choosing a template or example pre-fills the name and description; you can
change both before creating.

### Random products and the community pool

The random mode rolls a fake product — a name, a category, a one-line
description, a vision and an audience — and pre-fills the form with it.
**Creating** then drops you into the Guided Wizard with that framing already
in place.

Three things feed the roll: the built-in concepts, the products your own
connected agent invents (**✨ Invent with agent**, available while a runner is
online), and the **community pool** — the fake products other OpenV users have
shared. The pool is the one thing in OpenV every workspace reads and writes:
anything published there is visible to everyone, so it is deliberately jokes
and nothing else. What your agent invents joins it automatically, which is how
it grows without anyone doing chores — so keep real people, customers and
unreleased work out of the invention brief.

Above the card is a filter:

- **🎲 Random** — reroll over the whole pool, which is the mode's original
  behaviour.
- **Top 5 all time** — the five most-voted products ever.
- **Top 5 this week** — the five most-voted products of the last seven days,
  a rolling window rather than a Monday-to-Sunday one.

Each entry in a Top 5 list shows its votes and a **Use this** button that puts
it on the card and in the form.

**▲ Vote** on the card says "keep this one": one vote per account, pressed
again to take it back, and the counts you see are everyone's. The hint beside
it (*· N this week*) is that product's votes inside the weekly window. Only
products that actually reached the shared pool can be voted for — a built-in
concept, or an invention that stayed in this browser because the pool was
full or the name was taken, has nothing for anyone else to vote on, and the
arrow says so.

**⚑ Report** is the other side of the same coin: flag anything that does not
belong, and three different people reporting it hides it from everyone's roll
list pending review.

## Downloading a project

There is one way out of a project, and it is the **↓ Download** button — on the
project card here, and in the Requirements toolbar inside the project. It opens
a two-step wizard.

![The download wizard's first step: choose the format, then what goes in it.](/manual-images/projects/download.webp)

**1. Format** — what shape you need it in:

| Format | What it is |
| --- | --- |
| PDF specification | The document as a reader sees it: sections, artifacts, figures, traceability and each requirement's V&V status |
| Word document | The same specification as a .docx, for editing or review outside OpenV |
| JSON data | The complete project, which an OpenV import restores in full |
| CSV table | One row per artifact for a spreadsheet; links fold into a single column |
| Excel workbook (.xlsx) | A sheet per artifact type, a sheet of traceability links, and a cover naming the snapshot |
| ReqIF interchange | The OMG requirements interchange format, for other requirements tools; an OpenV import reads it back too |

**2. Content** — how much of it:

- **Sections** — tick the top-level sections to include. A section brings
  everything underneath it, however deep. Each shows how many artifacts it
  holds, so you can see what leaving one out costs.
- **Artifact types** — tick the types to include (requirements, test cases,
  and whatever else this project holds), and whether **Headings** come with
  them. Untick headings for a plain list of artifacts with no document
  structure around them.
- **Attachments** — tick the categories of file to bring along: figures,
  unnumbered images, documents, data files. Only the categories this project
  actually holds are offered. Ticking any makes the download a **.zip**: the
  document plus an \`attachments/\` folder, each file named by its figure
  reference where it has one.
- **Plan and tasks** — tick **The plan and its tasks** to bring the
  project's plan along: every task with its dates, effort, progress and who
  it is assigned to, and the milestones. It travels as a file in a
  \`plan/\` folder beside the document, in the format nearest the one you
  chose: JSON, CSV or a workbook beside those, a PDF beside a PDF or Word
  specification, and Microsoft Project XML beside ReqIF. It also makes the
  download a **.zip**. It is offered for the project as it stands, when it
  has a task or a milestone, and not for a baseline.
- **Child projects** — tick **The projects under this one** to take them
  along: each project beneath this one that you can read, every level
  down, travels as its own download with the same format and choices, in
  a folder of its name under \`projects/\` in the **.zip**, with its own
  plan if you ticked the plan. It is offered for a project that has
  projects under it, and not for a baseline.

The line at the foot of the wizard says what you are about to get — "1 of 3
sections, no headings, with figures" — and the button refuses to download a
selection that would produce an empty file.

Whatever you pick applies to whichever format you chose: the filters are
applied once, to the project snapshot, before the PDF or the CSV is built from
it. A baseline selected in the Requirements toolbar is downloaded instead of
the live project.

## Import

- **↑ Import Project** creates a new project from either of two files:
  - a JSON file produced by the wizard's **JSON data** format, which restores
    the project in full (attachment files aside);
  - a ReqIF file (\`.reqif\` or \`.xml\`), from OpenV or from another
    requirements tool, which brings the hierarchy, links, statuses and
    attributes. Attachments and embedded objects are not carried, and a file
    from another tool is read on a best-effort basis, so check the new
    project against the source before relying on it.
- Download/import is a simple way to move a project between servers or keep an
  offline copy.
- CSV, Excel, PDF and Word are one-way: snapshots to read or to hand to another
  tool, not something OpenV reads back.

## Inside a project

Opening a project shows the project menu with its pages, grouped under
**Plan**, **Define**, **Verify** and **Agents** on the rail down the left (see
*Getting started* → *Finding your way around*):

| Entry | What it is |
| --- | --- |
| Overview | Product definition, metrics, personas, needs, interviews |
| Requirements | The artifact tree — create, edit, link, baseline |
| Guided Definition | Step-by-step wizard from framing to committed requirements |
| V&V | Coverage, gaps, test runs, PDF report |
| Traceability | Traceability matrix grid |
| Board | Kanban board with human and agent assignees |
| Agents | Agent definitions and launcher |
| Automations | Scheduled and event-triggered agent runs |
| Runs | Agent run history and proposal review |
| Settings | Project access, repositories, agent auth, attributes, quality rules, danger zone |

**Settings** lists its sections down the left — General, Access,
Repositories, Agents, Attributes, Quality rules and, set apart in red, Danger
Zone — with the open one beside them under its own title and a line on what
it is for (on a phone the sections are a row of tabs along the top). In
**Quality rules** each wording check has a switch: off silences it, on brings
it back at the level it would speak at, and the menu beside it sets that
level — error, warning or info. Below the rules, **Priority from the
requirement text** lets a requirement's Priority follow its *shall*, *should*
or *may* until someone picks one (see *Editing, versions & history* in the
Requirements chapter). It is off until an editor turns it on.

**Projects** at the top of the rail takes you back to all projects. The
account menu at the right end of the top bar (on a phone, your name at the
foot of **More**) opens **Settings** (personal runner and agent
sign-ins) and **Sign out**.

## Project access (members)

Project membership is managed in **Settings → Access** inside the project:

- **Add a member by email.** Someone who already has an OpenV account joins
  straight away. Someone who has none is **invited**: OpenV emails them an
  invitation to the workspace that also opens this project, at the role you
  chose, and they join both when they accept it (see *Inviting someone who
  has no account yet* in *Workspace settings & teams*).
  - Inviting someone new brings them into the workspace and takes a seat
    there, so only a **workspace admin** can do it. A project owner who is
    not one is asked to have an admin invite the person first.
  - Invite them as an editor, reviewer or viewer; make them an owner once
    they have joined.
  - Someone who already has an invitation to the workspace keeps it, and it
    opens this project too; a pending admin invitation stays an admin one.
  - If the server has no email set up, the invitation link is shown once
    under the form for you to send.
  - On a workspace on the stable channel this arrives with its next stable
    release; until then an address with no account is refused, with a
    message asking them to sign up first.
- Each member has a **role** — **viewer**, **reviewer**, **editor**, or
  **owner** (the add form defaults to editor; whoever creates a project
  becomes its owner) — you can change it from the members table, and members
  can be removed. A **reviewer** reads everything a viewer reads and adds
  notes, comments and mentions, but cannot change the text, the links, a
  status or a setting.
- **Team access** grants a whole workspace team access to the project at once,
  with a role per grant. Teams themselves are defined in Workspace settings —
  see *Workspace settings & teams*. Everyone in the team is notified when it
  is given the project, or a new role on it, and when its access is removed.

![Settings → Access: the project's members and their roles, with Add member under them.](/manual-images/projects/access.webp)

## Share links

Under **Settings → Access → Share links** an owner mints links for people
who are not members:

- A **public** link opens the live project **read only**, to anyone who
  holds it, with no account: the tree, every artifact, its attributes and
  traceability. Attachments and comments are not part of the shared view.
- A **reviewer** link asks the holder to sign in (or create an account) and
  then makes them a **reviewer** of the project. A member who already holds
  a stronger role keeps it.

![Share links: choose public or reviewer, label the link, and revoke it when it is no longer needed.](/manual-images/projects/share-links.webp)

Give each link a label saying who it is for and, if you like, an expiry.
The link is shown **once**, when it is created — copy it then. **Revoke** a
link and it stops opening anything for everyone who has it. Pasted into
Slack, Discord, LinkedIn, Teams and the like, a link shows a preview card
naming the project and its workspace.

Contributor (editor) access is never a link: grant it by name or team above.

## Deleting a project

Use the ✕ on the project card, or **Settings → Danger Zone** inside the
project. Deletion removes the project and all of its artifacts — download first
if you might need it again.
`;

export default content;
