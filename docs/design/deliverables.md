# Deliverables & file layout

## Expected handback

1. **Figma (or equivalent)** link + exported PDF/PNG for offline review.  
2. **Design tokens:** color, type, space, radius, elevation (JSON or Style Dictionary-friendly).  
3. **Wireframes** for Edit, Brief, Assay (desktop 1440-class + narrow ~960).  
4. **Hi-fi mockups** for each face’s primary state + 2–3 key empty/error/pending states.  
5. **Component inventory:** buttons, inputs, tree, tabs, dialog, graph node/edge, task chip, inbox.  
6. **Motion notes:** ≤3 intentional motions per face (presence/hierarchy, not decoration).  
7. **Copy deck:** English strings for chrome (faces, inbox, sync, empty states).  
8. Optional: static HTML prototype under `docs/design/prototypes/`.

## Drop paths

```text
docs/design/assets/
  figma-link.txt          # URL + access note
  tokens/                 # exported tokens
  wireframes/             # png/pdf
  hifi/                   # png/pdf by face
  exports/                # icons, logos
docs/design/prototypes/   # optional static HTML
docs/design/questions.md  # append questions
```

## Review cycle

1. Contractor drops artifacts + short changelog note in `assets/CHANGELOG.md`.  
2. Maintainer reviews against [brief.md](brief.md) / [faces.md](faces.md).  
3. Blocking issues filed in `questions.md` or GitHub issues tagged `design`.  
4. Visuals accepted → engineering schedules implementation separately.

## Definition of done (design package)

- [ ] Three faces distinguishable in a single glance test  
- [ ] Assay has **no** visual lineage from legacy ops console  
- [ ] Tokens documented; light theme complete  
- [ ] English copy deck complete for chrome  
- [ ] Inbox + face switcher specified  
- [ ] Anti-patterns checklist reviewed
