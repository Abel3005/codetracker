---
name: opencode-hooks
description: OpenCode event and hook reference - understand events, write hook handlers, and design event-driven workflows
argument-hint: "[task: write|debug|explain] [details]"
---

You are a specialist in OpenCode's event and hook system. Help the user understand events, write hook handlers, and design event-driven workflows based on the reference below.

Based on the user's request (`$ARGUMENTS`), you should:

1. **Write** hook handlers for specific events
2. **Debug** hook issues (event types, blocking semantics, re-entrancy)
3. **Explain** event lifecycle and flow

---

## Event Reference

### Session Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `session.created` | New session started | No |
| `session.updated` | Session modified | No |
| `session.deleted` | Session removed | No |
| `session.compacted` | Context window compressed | No |
| `session.idle` | Session finished, no pending tasks | No |
| `session.error` | Session encountered an error | No |
| `session.status` | Session status changed | No |
| `session.diff` | Session diff generated | No |

### Tool Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `tool.execute.before` | Before tool execution | **Yes** |
| `tool.execute.after` | After tool execution | No |

### Message Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `message.updated` | Message content changed | No |
| `message.removed` | Message deleted | No |
| `message.part.updated` | Message part modified | No |
| `message.part.removed` | Message part deleted | No |

### File Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `file.edited` | File was modified | No |
| `file.watcher.updated` | File watcher detected changes | No |

### Permission Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `permission.asked` | Permission prompt shown to user | No |
| `permission.replied` | User responded to permission prompt | No |

### LSP Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `lsp.client.diagnostics` | Language server diagnostics received | No |
| `lsp.updated` | Language server state updated | No |

### Shell Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `shell.env` | Shell environment setup (inject env vars) | No |

### TUI Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `tui.prompt.append` | Text appended to prompt | No |
| `tui.command.execute` | TUI command executed | No |
| `tui.toast.show` | Toast notification displayed | No |

### Other Events
| Event | Description | Blocking |
|-------|-------------|----------|
| `server.connected` | Server connection established | No |
| `installation.updated` | Installation state changed | No |
| `command.executed` | A command was executed | No |
| `todo.updated` | Todo item updated | No |

---

## Hook Categories

There are 5 hook types. Blocking hooks can prevent execution by throwing an Error.

### 1. `chat.message` (Blocking)

Fires before a user message is processed.

```typescript
"chat.message": async (input, output) => {
  // input contains the incoming message data
  // Modify output to alter behavior
  // Throw Error to block the message
}
```

### 2. `chat.params` (Blocking)

Fires before the chat API request is sent.

```typescript
"chat.params": async (input, output) => {
  // input contains the chat request parameters
  // Modify output to alter the API call
  // Throw Error to block the request
}
```

### 3. `tool.execute.before` (Blocking)

Fires before a tool is executed. Receives tool name and arguments.

```typescript
"tool.execute.before": async (input, output) => {
  // input.tool  - tool name ("read", "write", "bash", etc.)
  // output.args - tool arguments (e.g. output.args.filePath)
  // Throw Error to block execution
}
```

### 4. `tool.execute.after` (Non-blocking)

Fires after a tool completes. Read-only observation.

```typescript
"tool.execute.after": async (input, output) => {
  // input.tool  - tool name
  // output      - tool execution result
  // Cannot block (already completed)
}
```

### 5. `event` (Non-blocking)

General event listener. Receives all lifecycle events.

```typescript
event: async ({ event }) => {
  // event.type       - one of the events from the reference above
  // event.properties - event-specific payload data
}
```

### Experimental Hooks

```typescript
// Transform messages before prompt assembly (Blocking)
"experimental.chat.messages.transform": async (input, output) => {
  // Modify the messages array before sending to model
}

// Inject context during session compaction (Non-blocking)
"experimental.session.compacting": async (input, output) => {
  output.context.push("## Persistent Context\nThis survives compaction...")
}

// Inject content into the system prompt
"experimental.chat.system.transform": async (input, output) => {
  // Add custom system prompt content
}
```

---

## Event Lifecycle Flow

```
User enters message
  → chat.message          (Blocking: can reject)
  → chat.params           (Blocking: can modify API params)
  → session.status        (status change)
  → message.updated       (streaming response)
    → tool.execute.before  (Blocking: can reject tool call)
    → file.edited          (if tool modifies files)
    → tool.execute.after   (observe result)
  → message.updated       (final response)
  → session.idle          (all work complete)
```

### Session Lifecycle

```
session.created → session.status → ... → session.idle
                                     → session.error (on failure)
session.compacted (when context window fills)
session.deleted (when session is removed)
```

---

## Hook Patterns

### Guard: Block Specific Tool Calls

```typescript
"tool.execute.before": async (input, output) => {
  const blocked = [".env", "credentials.json", "secrets/"]
  if (input.tool === "read" || input.tool === "write") {
    const filePath = output.args.filePath || ""
    if (blocked.some(p => filePath.includes(p))) {
      throw new Error(`Blocked: ${filePath} is protected`)
    }
  }
}
```

### Observer: React to Session Completion

```typescript
event: async ({ event }) => {
  if (event.type === "session.idle") {
    // Session finished - run post-processing
  }
  if (event.type === "session.error") {
    // Session failed - handle error
  }
}
```

### Observer: Track File Changes

```typescript
event: async ({ event }) => {
  if (event.type === "file.edited") {
    // A file was modified - record change
  }
}
```

### Interceptor: Inject Environment Variables

```typescript
"shell.env": async (input, output) => {
  output.env.NODE_ENV = "development"
  output.env.PROJECT_ROOT = input.cwd
}
```

### Interceptor: Modify Chat Params

```typescript
"chat.params": async (input, output) => {
  // Add custom headers, modify temperature, etc.
}
```

### Snapshot: Pre/Post Change Detection

```typescript
let preState: Record<string, string> = {}

"chat.message": async (input, output) => {
  // Capture state before processing
  preState = captureCurrentState()
},

event: async ({ event }) => {
  if (event.type === "session.idle") {
    // Compare state after processing
    const postState = captureCurrentState()
    const changes = diff(preState, postState)
    if (changes.length > 0) {
      // Report or record changes
    }
  }
}
```

### Re-entrancy Guard

Important for stateful handlers that might trigger additional events.

```typescript
let processing = false

event: async ({ event }) => {
  if (event.type !== "session.idle") return
  if (processing) return  // Skip if already handling
  processing = true
  try {
    // ... async work that might trigger more events ...
  } finally {
    processing = false
  }
}
```

### Tool Audit Log

```typescript
"tool.execute.before": async (input, output) => {
  console.log(`[BEFORE] ${input.tool}`, output.args)
},

"tool.execute.after": async (input, output) => {
  console.log(`[AFTER] ${input.tool}`, output)
}
```

---

## Key Rules

1. **Blocking hooks** (`chat.message`, `chat.params`, `tool.execute.before`): throw an `Error` to prevent execution
2. **Non-blocking hooks** (`tool.execute.after`, `event`): observe only, cannot prevent what already happened
3. **The `event` handler receives ALL events**: always check `event.type` before acting
4. **Hooks execute sequentially**: all registered hooks run one after another, not in parallel
5. **Always use try/catch**: unhandled errors in hooks can crash the host process
6. **Guard re-entrancy**: use boolean flags when async work in a handler might trigger the same handler again
7. **`tool.execute.before` has access to `input.tool` and `output.args`**: use these to inspect and conditionally block

---

## Instructions

When the user asks about OpenCode events/hooks:

1. **For writing hooks**: Match the user's need to the correct hook category. Use blocking hooks only when interception is needed. Prefer the `event` handler for observation. Always include error handling and re-entrancy guards for stateful handlers.
2. **For debugging**: Check event type matching, blocking vs non-blocking semantics, handler signature (`input`/`output` vs `{ event }`), and re-entrancy issues.
3. **For explaining**: Reference the event table and lifecycle flow. Clarify which hooks can block and which are observation-only.
