"""Map unmodified code and tagged texture uploads to Go cover positions."""
import difflib


def offsets(original, patched):
    seq = difflib.SequenceMatcher(None, original, patched, autojunk=False)
    spans = []
    wrapper = "ebiten.CoverageTag("
    for kind, a, b, i, j in seq.get_opcodes():
        if kind == "equal":
            spans.append((a+1, i+1, b-a))
        elif kind == "replace" and b == a+1 and j == i+2 and "ebiten.CoverageDraw" in patched[i]:
            # A title trace inserts a line and can reindent the call below it.
            # Require an exact match after removing leading indentation.
            old, new = original[a], patched[i+1]
            body = old.lstrip()
            if body and body == new.lstrip():
                spans.append((a+1, i+2, 1, len(old)-len(body)+1, len(body.encode()), len(new)-len(old)))
        elif kind == "replace" and b == a+1 and j == i+1 and wrapper in patched[i]:
            # A texture upload wrapped in an identity function. Only map a
            # column when the text of the original call is still identical.
            pre, args = patched[i].split(wrapper)
            if not original[a].startswith(pre):
                raise ValueError(patched[i])
            body = original[a][len(pre):]
            unchanged = 0
            while unchanged < min(len(body), len(args)) and args[unchanged] == body[unchanged]:
                unchanged += 1
            if unchanged == 0:
                raise ValueError(original[a])
            spans.append((a+1, i+1, 1, len(pre.encode())+1, len(body[:unchanged].encode()), len(wrapper)))
    return spans


def column_location(spans, y, x):
    for start, mapped, size, *tag in spans:
        if start <= y < start+size:
            if tag:
                col, length, shift = tag
                if not col <= x < col+length:
                    return None
                x += shift
            return mapped+y-start, x
    return None
