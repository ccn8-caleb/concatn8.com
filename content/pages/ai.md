---
title: Building with AI
summary: Why AI is useful, how I use it in practice, and where its limits are.
nav: true
nav_label: AI
order: 1
draft: true   # first draft from PHILOSOPHY.md; stories still waiting on .local/QUESTIONNAIRE.md §4
---

I build most of my projects with AI coding assistants. This page explains why, how
I work with them day to day, and where I draw the line. It's the public summary of
the modular philosophy I build by, which doubles as the instructions the assistants
follow.

## Why it's useful

AI has changed what one person can build. Writing code used to be the slow part.
Now it's often the fast part, which leaves more of my time for the parts that need
judgement: what to build, how the pieces fit together, and whether it's right.

That's how the [Japanese learning suite](/projects/) exists at all: three free apps,
each with its own tests, CI and release history, designed and directed by one person.

*(§4.3: what AI changes about what one person can build, in your words.)*

## How I use it in practice

- **I write the spec; the assistant writes the code.** I decide what a change should
  do and how it fits the rest of the system. Claude and Gemini do most of the
  implementation from that.
- **Written principles are the instructions.** Each repository has a short file
  pointing the assistant at the same rules I'd give a new colleague: fail loudly, keep
  one source of truth, document as you go, don't reinvent the wheel.
- **Small changes, every one reviewed.** I read every change before it merges.
  Automated checks run on every push, and only I decide what ships.
- **Guesses are marked.** When an assistant assumes something it couldn't confirm, it
  says so, and I check it.

*(§4.2: which tools for what, and anything about your workflow to add.)*

## Where the limits are

- **It doesn't own decisions.** Architecture, what ships, and anything that can't be
  undone stay with me.
- **It can be confidently wrong.** Code that looks right isn't the same as code that
  is right, which is why reviews, tests and CI gates aren't optional.
- **It only knows what it's told.** An assistant can't follow conventions that were
  never written down. Good documentation is what makes it useful, not an extra.
- **It speeds up mistakes as well as good work.** Without shared principles, an
  assistant will happily build the same thing twice, in two different ways.
- **Accountability doesn't move.** If something I ship is broken, insecure or unclear,
  that's on me, whoever typed it.

*(§4.3: where it has fallen short for you.)*

## In practice

*(§4.4: concrete stories, e.g. Shaberi from first commit to its arcade in days.)*
