# Draft structure

```markdown
<draft header>

Replies to <reviewer>. <One line noting the round scoped to, and what was excluded (older rounds, already-answered threads).>

## Replies

### [<path>:<line>](html_url) reply to <thread id>

> <quoted original comment body>

<The reply. One to three sentences; short bullets only when it answers more than one point.>

### [review](html_url) review <review id>

> <quoted review body>

<The reply.>

## Fixes to make

<Numbered list of agreed action items, deduped where multiple comments point at the same fix. Omit if nothing was agreed to.>
```

One `###` section per comment, in the order the reviewer posted them. The id after "reply to" is the thread id the host's reply call takes, per `skills/code-host-patterns`. `/pr-publish` posts each section's text after the quote; the heading and the quote are not posted, and neither is "Fixes to make". A `review` section answers a review-level body, which has no thread to reply in.
