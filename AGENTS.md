# Repository instructions

These instructions apply to the entire repository.

## Use a temporary Go build cache

- Run every Go command through `python3 macos/with_go_cache.py` from the repository root. Wrap the outer command when Python, Make or another tool launches Go. This includes tests, vet, builds, packaging, playtesting and graphics checks.
- The [wrapper](macos/with_go_cache.py) sets a fresh `GOCACHE` for the command and its children and removes that directory on exit, including failed runs. To reuse the cache for related commands, run one bounded batch inside the wrapper. Wait for all child jobs before exiting. Split long audits into batches so old builds are released along the way.
- After an interruption or cleanup error, check the exact temporary path printed by the wrapper. Once its processes have stopped, remove only that invocation’s leftover cache. Before finishing, verify that your caches are gone. Never change global Go settings, clear the shared build or module cache, or delete `.build/` wholesale to do this.

```sh
python3 macos/with_go_cache.py go test -mod=readonly ./game/magic/city
python3 macos/with_go_cache.py python3 macos/build.py --hd
python3 macos/with_go_cache.py sh -ec '
  go test -mod=readonly ./...
  go vet -mod=readonly ./game/magic/... ./lib/... ./macos/...
'
```

## Keep graphics checks small

- Use a fresh temporary `--out` for spot checks. Preserve the original campaign records, comparison baselines and restored movie. Run `python3 macos/storage.py` to [measure shared APFS storage](macos/coverage/README.md#where-the-space-in-build-went).
- Use the [gallery publishers](macos/playtest/README.md#lossless-screenshots) for completed runs. Archive full-size screenshots as lossless JPEG XL and use APFS clones where possible. Encoder success, size and dimensions are sufficient for conversion. Skip per-image decoding and pixel comparisons. Use `screenshots.resolve` for individual captures. Keep game artwork and thumbnails in their existing formats.

## Preserve saved campaigns across map changes

- When changing the map generator, terrain rules, movement or save format, check how the change affects existing campaigns. Older maps can have different dimensions and tile IDs. Keep them playable without regenerating the world or overwriting player files.
- Test the affected action after loading an older map, then save and reload in isolation. Cover both planes and a fresh campaign. Include a regression test with synthetic data when fixing a compatibility bug. Use local archives for the [terrain and legacy movement checks](docs/rules/movement.md#older-native-maps) and keep private saves out of Git.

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
