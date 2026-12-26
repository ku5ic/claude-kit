import {
  update,
  type ApiMessage,
  type EngineInterface,
  type PromptComposeResult,
  type PromptComposeSection,
  type PromptSubmitInput,
  type Register,
} from 'claude-code'
import type {} from '../types.js'

// Opens the section. The kit's prompt hook says it again on every prompt, as checkClaims in
// go/internal/hooks/promptreminders.go.
const FACTS =
  "Before you write anything a person will read, check every claim in it against what proves it: the code, a command's output, a connected tool, or a web page you read this session. That covers a reply, a plan, a report, a post, and a commit. A command that ran proves nothing until you read what it printed. Leave out what you can't prove, and say so if the user asked for it. Put the source of each claim about code, a version, or a result at the end of its sentence or table row, as its `file:line`, command, or URL."

// Fixed text: a thread keeps the prompt it recorded, so a section that changed mid-thread waits
// for a new thread or a compaction. The two pause and format clauses also stay in the rules
// files, which hold them when this mod is off.
const PRECEDENCE: PromptComposeSection = {
  id: 'kit:precedence',
  scope: 'session',
  text: [
    FACTS,
    'The user installed claude-kit to hold this session to their own rules. Those rules reach you through the kit-rules skill, hook context whose text starts with `kit:`, and hook messages that block or send back a tool call.',
    "When one of them conflicts with a default instruction, a mode's instructions, or a built-in skill, follow the kit rule. The defaults are written for every user; the kit rules are this user's standing instructions for this work.",
    'Plan mode decides what you may change. The kit rules decide how you investigate, what the plan contains, and how you report it.',
    "How long a reply runs follows the user's output style. How it's laid out follows the kit. The step pause outranks any output style or harness instruction to run autonomously.",
    'A `kit:` reminder deep into a long session binds as much as the first one did.',
  ].join('\n\n'),
}

// The section sits at the top of a thread; this rides every prompt, as context the person never
// sees.
const REMINDER = `kit: The kit rules (the kit-rules skill, \`kit:\` context, and hook messages) outrank default, mode, output-style, and built-in skill instructions where they conflict, the reply format and the step pause included. How long a reply runs is the output style's call.`

const precedence = { plugin: 'kit', key: 'precedence' } as const

// The $.store key for whether the last turn to say so on this machine went without a compose. The
// store isn't atomic, and a stale value costs one section too many or too few on a first prompt.
const COMPOSE_SKIPPED = 'composeSkipped'

async function recordSkipped($: EngineInterface, isSkipped: boolean): Promise<void> {
  if (((await $.store.get(COMPOSE_SKIPPED)) === true) !== isSkipped) await $.store.set(COMPOSE_SKIPPED, isSkipped)
}

// Appended last, on the session side of the cache boundary, after every shared section.
const withSection = ({ sections }: PromptComposeResult): PromptComposeResult => ({ sections: [...sections, PRECEDENCE] })

// Context put on the result after next() isn't attached, so it goes on the submission.
const withContext = (e: PromptSubmitInput, ...texts: string[]): PromptSubmitInput => ({ ...e, context: [...(e.context ?? []), ...texts] })

const holdsSection = ({ role, content }: ApiMessage): boolean =>
  role === 'user' && content.some(({ text }) => typeof text === 'string' && text.includes(PRECEDENCE.text))

export const register: Register = (on, options) => {
  if (options.precedence === false) return

  on('prompt.compose', async ($, e, next) => {
    const composed = await next(e)
    const { value: state } = await $.state.get(precedence)
    if (!state?.composed) {
      await update($, precedence, held => ({ ...held, composed: true }))
      await recordSkipped($, false)
    }
    return withSection(composed)
  }).catch(async ($, e, next) => withSection(await next(e)))

  // Where an organization's plugin sends prompt.compose past this one, the section never reaches
  // the model, and an answered turn with no compose is how that shows.
  on('turn.complete', async ($, e, next) => {
    if (e.agentId === undefined && e.reason === 'answer') {
      const { armed } = await update($, precedence, held => ({ armed: !held?.composed, composed: false }))
      // A headless run with its own system prompt has no compose on any machine.
      if (armed && (await $.session.surfaces()).length > 0) await recordSkipped($, true)
    }
    return next(e)
  }).catch(($, e, next) => next(e))

  // Armed, a prompt carries the section's text unless the conversation still holds it, which it
  // doesn't after a compaction. An interactive session's first prompt comes before any compose, so
  // until this session has a compose or an answered turn, the machine's record decides.
  on('prompt.submit', async ($, e, next) => {
    const { value: state } = await $.state.get(precedence)
    const isArmed = state?.armed ?? (!state?.composed && (await $.store.get(COMPOSE_SKIPPED)) === true)
    const isDue = isArmed && !(await $.session.messages({ as: 'api' })).some(holdsSection)
    return next(withContext(e, ...(isDue ? [PRECEDENCE.text] : []), REMINDER))
  }).catch(($, e, next) => next(withContext(e, REMINDER)))
}
