# slop-patterns sources

The sources and version notes behind this skill, for `/meta-refresh`. Nothing links here, so a session never loads it.

## SKILL.md

### References

- Wikipedia, Signs of AI writing: https://en.wikipedia.org/wiki/Wikipedia:Signs_of_AI_writing
- Kobak et al., excess vocabulary in PubMed: https://arxiv.org/abs/2406.07016
- Juzek and Ward, why ChatGPT delves: https://arxiv.org/abs/2412.11385
- Liang et al., LLM-modified arXiv abstracts: https://arxiv.org/abs/2404.01268
- Liang et al., LLM-modified peer reviews: https://arxiv.org/abs/2403.07183
- Reinhart et al., grammatical features of LLM text: https://arxiv.org/abs/2410.16107
- The Last Fingerprint, em dash rates by model: https://arxiv.org/abs/2603.27006
- Measuring AI slop: https://arxiv.org/abs/2509.19163
- Pangram, AI writing patterns (vendor, weaker evidence): https://www.pangram.com/blog/comprehensive-guide-to-spotting-ai-writing-patterns
- blader/humanizer (community, weaker evidence): https://github.com/blader/humanizer
- Pangram, signs of AI writing and AI phrases (vendor, weaker evidence): https://www.pangram.com/signs-of-ai-writing, https://www.pangram.com/blog/walking-through-ai-phrases
- Dynatrace style guide, removing AI writing patterns (vendor, weaker evidence): https://styleguide.dynatrace.com/docs/best-practices/remove-ai-writing-patterns-from-content
- US plain language guide, style and short words: https://digital.gov/guides/plain-language/writing/style, https://digital.gov/guides/plain-language/principles/short-simple
- Microsoft Writing Style Guide, simple words: https://learn.microsoft.com/en-us/style-guide/word-choice/use-simple-words-concise-sentences
- Google developer style guide, word list and tone: https://developers.google.com/style/word-list, https://developers.google.com/style/tone
- GitLab documentation word list: https://docs.gitlab.com/development/documentation/styleguide/word_list/
- GOV.UK style guide, A to Z: https://guidance.publishing.service.gov.uk/writing-to-gov-uk-standards/style-guides/a-to-z-style-guide/
- European Commission, How to write clearly: https://op.europa.eu/en/publication-detail/-/publication/725b7eb0-d92e-11e5-8fea-01aa75ed71a1
- Plain English Campaign, free guides: https://plainenglish.co.uk/free-guides
- Anthropic frontend-design skill: https://github.com/anthropics/skills/tree/main/skills/frontend-design
- Anthropic, Harness design for long-running apps: https://www.anthropic.com/research/harness-design-long-running-apps
- Taking Responsibility for AI-Generated Content, the company page behind the reader-cost checks in SKILL.md, Before writing.

### Version notes

Checked: 2026-12-20 against Wikipedia revision 1392426140 and the papers above

- AI phrases, 2026-12-25: added `finds-you-well`, `less-more`, `staged-reveal`, `dive-in`, `core-claim`, `pre-rebuttal`, `double-hedge`, `thrilled`, `stock-frame`, `stock-praise`, and `when-it-comes-to` (tier 3), and widened `offer-more`, `as-an-ai`, `not-only`, `significance`, and `worth-noting`. Each phrase was matched on the raw page of the source naming it. Most rest on blader/humanizer or Pangram alone, the weaker evidence.
- The trial behind them: `kit slop` on 2,687,174 words of Git 2.34, Go 1.17, and Python 3.10 docs and comments, all from 2021. The bar was 1 hit in 100,000 words. `not-only` hit 0.45, `worth-noting` 0.30, `double-hedge` 0.22, and each other added or widened rule 0.04 or less.
- Left out, since no page fetched names them: `rest assured`, `game-changer`, `key takeaway`, `comes into play`, `double-edged sword`, `at the end of the day`, and a "The result?" opener.
- `slop.waste`, 2026-12-25: each word is on the raw page or PDF of a guide above, or is an inflection of one that is. `basically`, `obviously`, `of course`, and `extremely` rest on the Plain English Campaign alone, whose guide can't be copied without permission, so nothing else came from it by itself. `just`, `currently`, and `etc.` stayed out, since they often carry meaning. At 3 words and 1 in 100, 13 of the 2,289 documents from 2021 (0.57%) are flagged. None of this repo's 99 plans and scratch reports was.
- Wikipedia rev 1392426140 (2026-12-19): the era word lists are unchanged. The hedging entry widens from "does not by itself establish" to "does not [by itself] establish that", and its examples add "should be distinguished from". On Go's standard-library comments the two hit once and never. The `corrective-framing` rule is left as it is, since widening a blocking rule is the author's call. No paper since 2026-12-03 measures word or construction rates. https://en.wikipedia.org/w/index.php?title=Wikipedia:Signs_of_AI_writing&diff=1392426140&oldid=1389312341
- Wikipedia rev 1389312341 (2026-12-03): the two revisions since 1388199657 add example quotes only, so no word list or construction changed and no word was probed. `commendable` and `comprehensive` trace to Liang et al. 2403.07183 Table 2 (Figure 1 gives `commendable` 9.8x), and `realm` to Juzek and Ward 2412.11385's focal-word table. principles.md no longer says arXiv 2509.19163 ranks density, relevance, and tone above word choice. https://en.wikipedia.org/w/index.php?title=Wikipedia:Signs_of_AI_writing&diff=1389312341&oldid=1388199657
- Wikipedia rev 1387897756 (2026-11-25): added `causal`, `correlate`, and `challenge`, from the Grok and mid-2026 lists. Probed as tier 2 rules on 2.37M words of Go 1.26 standard-library comments, they hit 0, 2, and 4 times; `valuable` (6), `empirical` (7), `matters` (49), and `key` (1,981) stayed out. No Go tree from before 2022 was on hand, so the corpus is newer than the 151k-word one. `comprehensive`, `realm`, and `commendable` weren't found on either revision's lists, and stay pending a check of where they came from. https://en.wikipedia.org/w/index.php?title=Wikipedia:Signs_of_AI_writing&action=raw&oldid=1387897756

## The lexicon, `kit.d/slop.yml`

### Claims

- Relevance, density, and tone are the strongest of seven codes predicting a slop label (β 0.06, 0.05, 0.05, section 5.1), word complexity sits inside tone, and syntax-only features beat lexical-only ones (Figure 4). The paper never ranks its codes against word choice. "Measuring AI 'Slop' in Text", arXiv 2509.19163.
- Wikipedia's mid-2026 word list cites a single product review, so the words that rest on it alone (`quietly`, `dependable`, `echoed`, `universally`) are the weakest on the list. The page is CC BY-SA, summarized in the kit's own words, never quoted.
- The human-text test corpus is pre-2022 Go stdlib comments and Markdown docs, 151k words. `prioritize`, `practical`, `clearer`, `steady`, and `seamless` failed it: they're common in human technical prose, or had no source.

## reference/design.md, design-review.md, and design-tells.md

### Claims

- The second look to avoid, the eyebrow, the arrow after link labels, and gradient washes: Anthropic's frontend-design skill. The first look is observation with no published source, and a human default before it: Laravel Jetstream's 2020 to 2022 scaffolding uses `indigo-*` 22 times.
- Emoji in headings and promotional language: Wikipedia, "Signs of AI writing".
- The four criteria in design-review.md and their order: "Harness design for long-running apps", published 2026-03-24, checked 2026-11-25. Its author weighted design quality and originality over craft and functionality, where Claude "already scored well".
