# Team Workflow

## Branches
- `main` — final, tested code
- `dev` — shared branch for exchanging code
- `<your-name>` — your personal branch where you work

---

## Daily Workflow

### 1. Work on your own branch
```bash
git checkout <your-name>
# write code...
git add .
git commit -m "description of changes"
```

### 2. Share your code with the team (push to dev)
```bash
git checkout dev
git merge <your-name>
git push origin dev
```

### 3. Get the team's code from dev
```bash
git checkout dev
git pull origin dev
git checkout <your-name>
git merge dev
```

---

## Rules
- Never push directly to `main`
- `dev` is for sharing code — not final product
- Commit often with descriptive messages
