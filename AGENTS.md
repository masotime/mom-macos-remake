# Repository instructions

These instructions apply to the entire repository.

## Commit and push as you go

- At the start of a task, check `git status -sb` and `git remote get-url --push origin`. The destination is `masotime/mom-macos-remake` on GitHub. The default branch is `main`.
- At each meaningful milestone, run the relevant checks, commit the completed work, and push it to the current branch on `origin`. Do this throughout longer tasks and before finishing. The owner has authorized routine commits and pushes without another confirmation unless they say otherwise.
- Stage only the intended files or hunks. Preserve unrelated work, including changes already staged by the user. Review `git diff --cached --name-status` and `git diff --cached` before committing. Check the source of any binary files.
- Review every outgoing commit before pushing, including intermediate commits. Never force-push. Verify that the remote branch points to the pushed commit and report the commit or any blocker.

## Never commit or push GOG data

- Keep GOG installers, executables, manuals, original game archives (`.LBX`), and content extracted from them out of Git. This includes restored cinematic frames, copied icons, test fixtures containing game data, and packaged apps. Renaming, compressing, converting, or embedding the data does not make it safe to commit.
- Keep the original files outside the repository and point `MOM_DATA` at the local Classic DOS directory. Keep `.build/`, `dist/`, player saves, and personal presets local. Commit project-authored art, source code, restoration tools, and checksums so the game can be rebuilt using the [README](README.md).
- Never force-add ignored game data. Git already tracks `data/data/data.zip` as a text placeholder. Never commit a real archive in its place. Ignore rules do not protect tracked files.
- If a staged file or outgoing commit may contain GOG data, stop that commit or push until verified safe. Deleting the file in a later commit still leaves it in history.
