/**
 * CodeTracker OpenCode Plugin
 *
 * Self-contained plugin that ports all CodeTracker client logic
 * (file scanning, pattern matching, SHA256 hashing, change detection, server API)
 * into a single TypeScript file using only built-in APIs.
 *
 * Hook mapping:
 *   Claude Code UserPromptSubmit → OpenCode chat.message (blocking)
 *   Claude Code Stop             → OpenCode event session.idle (non-blocking)
 */

import * as fs from "node:fs"
import * as path from "node:path"
import * as crypto from "node:crypto"

// ---------------------------------------------------------------------------
// Types & Interfaces
// ---------------------------------------------------------------------------

interface AutoSnapshotConfig {
  enabled?: boolean
  min_interval_seconds?: number
  skip_patterns?: string[]
  only_on_changes?: boolean
}

interface Config {
  version?: string
  server_url?: string
  ignore_patterns: string[]
  track_extensions: string[]
  max_file_size?: number
  auto_snapshot?: AutoSnapshotConfig
}

interface Credentials {
  api_key: string
  username?: string
  email?: string
  current_project_hash: string
}

interface FileInfo {
  hash: string
  content: string
  size: number
}

interface FileHash {
  hash: string
  size: number
}

interface TranscriptState {
  session_id: string
  last_sent_line: number
  last_sent_at: string
}

interface SnapshotData {
  files?: Record<string, FileHash>
  transcript?: TranscriptState
  [key: string]: unknown // support old flat format
}

interface SessionData {
  pre_snapshot_id: string
  prompt: string
  claude_session_id: string
  started_at: string
}

interface Change {
  file_path: string
  type: "A" | "M" | "D"
  hash?: string
  content?: string
  previous_hash?: string
}

// ---------------------------------------------------------------------------
// Utility Functions
// ---------------------------------------------------------------------------

function loadJSON<T>(filePath: string): T | null {
  try {
    return JSON.parse(fs.readFileSync(filePath, "utf8")) as T
  } catch {
    return null
  }
}

function saveJSON(filePath: string, data: unknown): void {
  fs.mkdirSync(path.dirname(filePath), { recursive: true })
  fs.writeFileSync(filePath, JSON.stringify(data, null, 2), "utf8")
}

/**
 * Convert gitignore-style pattern to regex string.
 * Supports: *, **, ?, and path separators.
 */
function patternToRegex(pattern: string): string {
  let result = ""
  let i = 0

  while (i < pattern.length) {
    const ch = pattern[i]

    if (ch === "*") {
      if (pattern[i + 1] === "*") {
        if (pattern[i + 2] === "/") {
          result += "(?:.*/)?"
          i += 3
          continue
        } else if (i + 2 === pattern.length) {
          result += ".*"
          i += 2
          continue
        }
        result += ".*"
        i += 2
      } else {
        result += "[^/]*"
        i++
      }
    } else if (ch === "?") {
      result += "[^/]"
      i++
    } else if ("[.+^${}()|\\]".includes(ch)) {
      result += "\\" + ch
      i++
    } else {
      result += ch
      i++
    }
  }

  return result
}

/**
 * Match a single gitignore pattern against a path.
 */
function matchPattern(
  pattern: string,
  relativePath: string,
  basename: string,
): boolean {
  const normalizedPath = relativePath.replace(/\\/g, "/")

  // Directory patterns (ending with /)
  if (pattern.endsWith("/")) {
    const dirPattern = pattern.slice(0, -1)
    const regex = patternToRegex(dirPattern)
    const pathRegex = new RegExp("^" + regex + "(/.*)?$")
    return pathRegex.test(normalizedPath)
  }

  // Pattern with no slash: match against basename or any path component
  if (!pattern.includes("/")) {
    const regex = patternToRegex(pattern)
    const nameRegex = new RegExp("^" + regex + "$")

    if (nameRegex.test(basename)) return true

    const parts = normalizedPath.split("/")
    for (const part of parts) {
      if (nameRegex.test(part)) return true
    }

    return false
  }

  // Pattern with slash: match against full relative path
  const regex = patternToRegex(pattern)
  const pathRegex = new RegExp("^" + regex + "$")
  return pathRegex.test(normalizedPath)
}

function shouldIgnorePath(
  filePath: string,
  projectRoot: string,
  config: Config,
): boolean {
  const relativePath = path.relative(projectRoot, filePath)
  const basename = path.basename(filePath)

  for (const pattern of config.ignore_patterns) {
    if (matchPattern(pattern, relativePath, basename)) return true
  }

  return false
}

function shouldTrackFile(
  filePath: string,
  projectRoot: string,
  config: Config,
): boolean {
  if (shouldIgnorePath(filePath, projectRoot, config)) return false
  const ext = path.extname(filePath)
  return config.track_extensions.includes(ext)
}

/**
 * Get file data from snapshot (handles both old flat format and new structure).
 */
function getSnapshotFiles(
  snapshot: SnapshotData | null,
): Record<string, FileHash> | null {
  if (!snapshot) return null
  if (snapshot.files) return snapshot.files as Record<string, FileHash>
  const keys = Object.keys(snapshot)
  if (
    keys.length > 0 &&
    !keys.includes("files") &&
    !keys.includes("transcript")
  ) {
    return snapshot as unknown as Record<string, FileHash>
  }
  return null
}

function getSnapshotTranscript(
  snapshot: SnapshotData | null,
): TranscriptState | null {
  if (!snapshot) return null
  return snapshot.transcript || null
}

// ---------------------------------------------------------------------------
// Core Logic
// ---------------------------------------------------------------------------

/**
 * Recursively scan and collect all tracked files with hashes.
 */
function getTrackedFiles(
  projectRoot: string,
  config: Config,
): Record<string, FileInfo> {
  const trackedFiles: Record<string, FileInfo> = {}
  const maxSize = config.max_file_size || 1024 * 1024

  function scanDirectory(dir: string): void {
    try {
      const entries = fs.readdirSync(dir, { withFileTypes: true })

      for (const entry of entries) {
        const fullPath = path.join(dir, entry.name)

        if (entry.isDirectory()) {
          if (shouldIgnorePath(fullPath, projectRoot, config)) continue
          scanDirectory(fullPath)
        } else if (
          entry.isFile() &&
          shouldTrackFile(fullPath, projectRoot, config)
        ) {
          try {
            const stats = fs.statSync(fullPath)
            if (stats.size > maxSize) continue

            const content = fs.readFileSync(fullPath)
            const hash = crypto
              .createHash("sha256")
              .update(content)
              .digest("hex")
            const relativePath = path
              .relative(projectRoot, fullPath)
              .replace(/\\/g, "/")

            trackedFiles[relativePath] = {
              hash,
              content: content.toString("utf8"),
              size: stats.size,
            }
          } catch {
            // Skip files with read errors
          }
        }
      }
    } catch {
      // Skip directories with read errors
    }
  }

  scanDirectory(projectRoot)
  return trackedFiles
}

/**
 * Calculate file changes between current state and previous snapshot.
 * Uses "A"/"M"/"D" consistently.
 */
function calculateDiff(
  currentFiles: Record<string, FileInfo>,
  previousFiles: Record<string, FileHash> | null,
): Change[] {
  const changes: Change[] = []

  if (!previousFiles) {
    for (const [filePath, info] of Object.entries(currentFiles)) {
      changes.push({
        file_path: filePath,
        type: "A",
        hash: info.hash,
        content: info.content,
      })
    }
    return changes
  }

  for (const [filePath, info] of Object.entries(currentFiles)) {
    const prev = previousFiles[filePath]

    if (!prev) {
      changes.push({
        file_path: filePath,
        type: "A",
        hash: info.hash,
        content: info.content,
      })
    } else if (prev.hash !== info.hash) {
      changes.push({
        file_path: filePath,
        type: "M",
        hash: info.hash,
        content: info.content,
        previous_hash: prev.hash,
      })
    }
  }

  for (const filePath of Object.keys(previousFiles)) {
    if (!currentFiles[filePath]) {
      changes.push({
        file_path: filePath,
        type: "D",
        previous_hash: previousFiles[filePath].hash,
      })
    }
  }

  return changes
}

// ---------------------------------------------------------------------------
// API Functions
// ---------------------------------------------------------------------------

async function sendSnapshot(
  serverUrl: string,
  apiKey: string,
  payload: Record<string, unknown>,
): Promise<string | null> {
  try {
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 10000)

    const response = await fetch(`${serverUrl}/api/snapshots`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-API-Key": apiKey,
      },
      body: JSON.stringify(payload),
      signal: controller.signal,
    })

    clearTimeout(timeout)

    if (!response.ok) return null
    const data = (await response.json()) as { snapshot_id?: string }
    return data.snapshot_id || null
  } catch {
    return null
  }
}

async function sendInteraction(
  serverUrl: string,
  apiKey: string,
  payload: Record<string, unknown>,
): Promise<string | null> {
  try {
    const controller = new AbortController()
    const timeout = setTimeout(() => controller.abort(), 10000)

    const response = await fetch(`${serverUrl}/api/interactions`, {
      method: "POST",
      headers: {
        "Content-Type": "application/json",
        "X-API-Key": apiKey,
      },
      body: JSON.stringify(payload),
      signal: controller.signal,
    })

    clearTimeout(timeout)

    if (!response.ok) return null
    const data = (await response.json()) as { snapshot_id?: string }
    return data.snapshot_id || null
  } catch {
    return null
  }
}

// ---------------------------------------------------------------------------
// Build snapshot file data (hash + size only, no content)
// ---------------------------------------------------------------------------

function buildFilesData(
  currentFiles: Record<string, FileInfo>,
): Record<string, FileHash> {
  const filesData: Record<string, FileHash> = {}
  for (const [filePath, info] of Object.entries(currentFiles)) {
    filesData[filePath] = { hash: info.hash, size: info.size }
  }
  return filesData
}

// ---------------------------------------------------------------------------
// Plugin Export
// ---------------------------------------------------------------------------

export default async ({
  directory,
}: {
  directory: string
  [key: string]: unknown
}) => {
  const projectRoot = directory
  const trackerDir = path.join(projectRoot, ".codetracker")
  const configFile = path.join(trackerDir, "config.json")
  const credentialsFile = path.join(trackerDir, "credentials.json")
  const cacheDir = path.join(trackerDir, "cache")
  const lastSnapshotFile = path.join(cacheDir, "last_snapshot.json")
  const sessionFile = path.join(cacheDir, "current_session.json")

  let currentSession: SessionData | null = null
  let processing = false

  return {
    // -----------------------------------------------------------------
    // Pre-prompt: fires before the AI processes the user's message
    // -----------------------------------------------------------------
    "chat.message": async (input: unknown, _output: unknown) => {
      try {
        // Extract prompt text from input
        const prompt =
          typeof input === "string"
            ? input
            : JSON.stringify(input)

        if (!prompt.trim()) return

        const sessionId = crypto.randomUUID()
        const timestamp = new Date().toISOString()

        const config = loadJSON<Config>(configFile)
        const credentials = loadJSON<Credentials>(credentialsFile)

        if (
          !config ||
          !credentials ||
          !credentials.api_key ||
          !credentials.current_project_hash
        )
          return

        // Check auto-snapshot enabled
        const autoConfig = config.auto_snapshot || {}
        if (autoConfig.enabled === false) return

        // Skip prompts matching skip_patterns
        const skipPatterns = autoConfig.skip_patterns || []
        for (const pattern of skipPatterns) {
          if (new RegExp(pattern, "i").test(prompt)) return
        }

        // Scan files and calculate changes
        const currentFiles = getTrackedFiles(projectRoot, config)
        const previousSnapshotData = loadJSON<SnapshotData>(lastSnapshotFile)
        const previousFiles = getSnapshotFiles(previousSnapshotData)
        const previousTranscript = getSnapshotTranscript(previousSnapshotData)
        const changes = calculateDiff(currentFiles, previousFiles)

        const serverUrl = config.server_url || "http://localhost:5000"

        const snapshotId = await sendSnapshot(serverUrl, credentials.api_key, {
          project_hash: credentials.current_project_hash,
          message: `[AUTO-PRE] ${prompt}`,
          changes,
          claude_session_id: sessionId,
        })

        if (!snapshotId) return

        // Save session state (in-memory + disk backup)
        const session: SessionData = {
          pre_snapshot_id: snapshotId,
          prompt,
          claude_session_id: sessionId,
          started_at: timestamp,
        }
        currentSession = session
        saveJSON(sessionFile, session)

        // Update last_snapshot.json (preserve transcript state)
        const filesData = buildFilesData(currentFiles)
        const snapshotData: SnapshotData = {
          files: filesData,
          ...(previousTranscript && { transcript: previousTranscript }),
        }
        saveJSON(lastSnapshotFile, snapshotData)
      } catch {
        // Never throw — never block the AI
      }
    },

    // -----------------------------------------------------------------
    // Post-prompt: fires when the session becomes idle
    // -----------------------------------------------------------------
    event: async ({ event }: { event: { type: string } }) => {
      if (event.type !== "session.idle") return
      if (processing) return
      processing = true

      try {
        // Load session from memory or fall back to disk
        const session =
          currentSession || loadJSON<SessionData>(sessionFile)
        if (!session) return

        const config = loadJSON<Config>(configFile)
        const credentials = loadJSON<Credentials>(credentialsFile)

        if (
          !config ||
          !credentials ||
          !credentials.api_key ||
          !credentials.current_project_hash
        )
          return

        const currentFiles = getTrackedFiles(projectRoot, config)
        const previousSnapshotData = loadJSON<SnapshotData>(lastSnapshotFile)
        const previousFiles = getSnapshotFiles(previousSnapshotData)
        const changes = calculateDiff(currentFiles, previousFiles)

        // Optionally skip if no changes
        const autoConfig = config.auto_snapshot || {}
        if (changes.length === 0 && autoConfig.only_on_changes) return

        const serverUrl = config.server_url || "http://localhost:5000"
        const timestamp = new Date().toISOString()

        const postSnapshotId = await sendInteraction(
          serverUrl,
          credentials.api_key,
          {
            project_hash: credentials.current_project_hash,
            message: `[AUTO-POST] ${session.prompt}`,
            changes,
            parent_snapshot_id: session.pre_snapshot_id,
            claude_session_id: session.claude_session_id,
            started_at: session.started_at,
            ended_at: timestamp,
          },
        )

        // Update last_snapshot.json
        if (postSnapshotId) {
          const filesData = buildFilesData(currentFiles)
          saveJSON(lastSnapshotFile, { files: filesData })
        }

        // Clean up session
        currentSession = null
        try {
          fs.unlinkSync(sessionFile)
        } catch {
          // Ignore deletion errors
        }
      } catch {
        // Never throw
      } finally {
        processing = false
      }
    },
  }
}
