# Opposing wizards

## Research

[1.31 decision path](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/AISPELL.c#L304-L641) · [standard rival AI](../../game/magic/ai/research.go) · [tests](../../game/magic/ai/research_test.go)

HD always took the least expensive offer. Each new choice now prompts a power review and a weighted draw from actual offers. Familiar spell groups receive a twelvefold cost penalty. Combat summons and unfamiliar tactical magic, specific counters, Summon Hero and the human's primary realm can matter. Longer projects become less likely at two integer thresholds. The highest positive adjusted cost gets weight two and cheap projects get up to 52. Unranked spells have zero weight, with the first slot as fallback when every weight is zero. Empty hands release research power. The optional aggressive mode retains its existing research policy.

The DOS estimate uses the research income of Earth to Mud and passes a realm number as a spell number to [the bonus function](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/CITYCALC.c#L1049-L1124). This gives a Nature candidate only Sage Master and applies Nature bonuses to other realms during the estimate. Kept this quirk local to choice. The actual turns use [the chosen spell's real bonuses](wizards.md). Synthetic tests enumerate every draw for a three-offer hand and distinguish estimates from earned progress.

For evidence on known spell checks, `WIZARDS.EXE` at 0xCB776–0xCB782 returns one for known, the reverse of the condition in [this reconstruction](https://github.com/jbalcomb/ReMoM/blob/ab2e44aa3ab43e6dafaffc34da17238055839dba/MoM/src/AIDUDES.c#L783-L806).
