// User manual chapter: Stakeholder interviews.
const content = `
# Interviews

Interviews let stakeholders talk to an **AI interviewer** through a public
link — no account needed. The agent asks questions based on your brief and
records candidate user needs as it learns them.

Interviews live on the project's **Overview** page, in the **User interviews**
section.

## Creating an interview

Click **+ New interview**:

- **Interview name** — e.g. "Machinist onboarding feedback".
- **Brief for the interviewer agent** — what the interview should find out:
  topics, tone, questions to cover.
- **Persona** (optional) — link the interview to the persona the participant
  represents. Several interviews can share one persona, so you can compare how
  different people in the same role describe their needs. The persona's title
  and description are included in the interviewer agent's context.

![The new interview form: its name, the interviewer's brief and a persona.](/manual-images/interviews/new-interview.webp)

## Sharing invite links

Click **Copy invite link** on an interview to create an invite and copy its
URL. The link opens a public, mobile-friendly chat page:

1. The participant enters their name.
2. They chat with the interviewer agent — replies stream in live.
3. When they're done, the session is complete.

![Interviews: ① + New interview, and on an open interview ② Copy invite link and ③ Email invite.](/manual-images/interviews/interviews.webp)

### Emailing an invite

To have OpenV send the invite for you, click **Email invite** on an open
interview and enter the person's email address. OpenV makes a new invite,
names it after the address, and emails them the link with the interview's
name and yours. They need no account: the link opens the same chat page.

- Each address gets its own link, so you can tell the sessions apart.
- The email asks them not to forward it: anyone with the link can answer in
  their place.
- If email is not set up on the server, OpenV still makes the invite and
  shows you the link to send yourself.
- Emailing invites counts towards the same hourly allowance as workspace
  invitations, so a long list may have to wait a little.

Invite links are token-authenticated and can be revoked: **Close** an
interview and its invite links stop working (you'll be asked to confirm).
Closing is permanent — a closed interview can't issue new invites, so create
a new interview if you need more sessions.

The interviewer agent needs a runner online to reply — automations-style
ownerless routing applies, so a hosted runner keeps interviews responsive even
when no one is at their desk (see *Runs & runners*).

## Reviewing sessions

Expand an interview to see its **sessions** — one per participant, with name,
status, and start time.

- Open a session to read the full **transcript**.
- Sessions can carry a **summary** produced by the agent, highlighted above
  the transcript.
- Use the **persona filter** above the interview list to focus on interviews
  linked to one persona (or those with none).

Candidate user needs recorded by the interviewer land in the project as
**draft** user-need artifacts, tagged with the interview session they came
from — review them in the Requirements view. Generated content never
masquerades as reviewed work.
`;

export default content;
