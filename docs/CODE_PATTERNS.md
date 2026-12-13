# Code Patterns for MrRSS

This document provides common coding patterns and best practices for the MrRSS project.

## Table of Contents

- [Code Organization Guidelines](#code-organization-guidelines)
- [Settings Management](#settings-management)
- [Backend Patterns (Go)](#backend-patterns-go)
- [Frontend Patterns (Vue)](#frontend-patterns-vue)
- [Styling Patterns](#styling-patterns)
- [API Communication](#api-communication)

## Code Organization Guidelines

### File Size

When a file becomes too long (typically over 300-400 lines), consider refactoring:

- **Go**: Extract related functions into separate files within the same package
- **Vue**: Split into smaller components or extract logic into composables
- **TypeScript**: Extract utilities into separate modules

### Folder Organization

When a folder contains too many files (typically over 10-15 files), create subfolders:

- Group by feature or domain (e.g., `handlers/article/`, `handlers/feed/`)
- Keep related tests alongside their source files
- Use index files for clean exports when appropriate

### Build Verification

Before completing any significant change, verify the build:

```bash
wails3 build
```

This ensures the application can be properly packaged and distributed.

## Settings Management

**✅ UPDATED**: The settings system has been optimized with schema-driven code generation!

### Quick Method (Recommended)

Adding a new setting now requires **only 1-3 steps**:

#### Step 1: Edit Schema

Edit `internal/config/settings_schema.json`:

```json
"new_feature_enabled": {
  "type": "bool",
  "default": false,
  "category": "general",
  "encrypted": false,
  "frontend_key": "newFeatureEnabled"
}
```

#### Step 2: Generate Code

```bash
go run tools/settings-generator/main.go
```

This automatically generates:

- Backend types and handlers
- Frontend types and composables
- Database initialization keys
- Default values

#### Step 3: Add UI (Optional)

Add to your settings component:

```vue
<SettingItem :title="t('newFeatureEnabled')">
  <Toggle
    :model-value="settings.newFeatureEnabled"
    @update:model-value="updateSetting('newFeatureEnabled', $event)"
  />
</SettingItem>
```

### Complete Documentation

See **[docs/SETTINGS.md](SETTINGS.md)** for:

- Complete step-by-step guide
- Detailed examples
- Troubleshooting tips
- Best practices

### Verification

After running the generator, verify:

```bash
# Build backend
go build

# Build frontend
cd frontend && npm run build

# Run tests
go test ./internal/config
```

### Legacy Method (Deprecated)

The old manual method of editing 8+ files is **deprecated**. All new settings should use the schema-driven approach above.

If you need to maintain old manually-written settings, refer to the git history for the old checklist, but note that it's highly error-prone and should be avoided.

## Backend Patterns (Go)

### Handler Method Pattern

Always use `context.Context` for exported methods and proper error wrapping:

```go
func (h *Handler) GetArticles(ctx context.Context, feedID int) ([]models.Article, error) {
    if feedID < 0 {
        return nil, errors.New("invalid feed ID")
    }

    articles, err := h.DB.GetArticles(ctx, feedID)
    if err != nil {
        return nil, fmt.Errorf("failed to get articles: %w", err)
    }

    return articles, nil
}
```

**Key Points**:

- Use `context.Context` as first parameter
- Validate inputs early
- Wrap errors with `fmt.Errorf` and `%w`
- Return zero values and errors, not panics

### Database Query Pattern

Always use prepared statements with proper cleanup:

```go
func (db *DB) GetArticlesByFeed(feedID int, isRead bool) ([]models.Article, error) {
    // Prepare statement
    stmt, err := db.conn.Prepare(`
        SELECT id, title, url, content, published_at, is_read, is_favorite
        FROM articles
        WHERE feed_id = ? AND is_read = ?
        ORDER BY published_at DESC
    `)
    if err != nil {
        return nil, fmt.Errorf("prepare statement: %w", err)
    }
    defer stmt.Close()

    // Execute query
    rows, err := stmt.Query(feedID, isRead)
    if err != nil {
        return nil, fmt.Errorf("execute query: %w", err)
    }
    defer rows.Close()

    // Scan results
    var articles []models.Article
    for rows.Next() {
        var article models.Article
        err := rows.Scan(
            &article.ID,
            &article.Title,
            &article.URL,
            &article.Content,
            &article.PublishedAt,
            &article.IsRead,
            &article.IsFavorite,
        )
        if err != nil {
            return nil, fmt.Errorf("scan row: %w", err)
        }
        articles = append(articles, article)
    }

    // Check for iteration errors
    if err := rows.Err(); err != nil {
        return nil, fmt.Errorf("iterate rows: %w", err)
    }

    return articles, nil
}
```

**Key Points**:

- Use prepared statements for all queries
- Always `defer Close()` on statements and rows
- Scan into proper types
- Check `rows.Err()` after iteration
- Use proper error wrapping

### Settings Management Pattern

Settings are stored as key-value strings in the database:

```go
// Get setting with default value
func (db *DB) GetSetting(key string, defaultValue string) string {
    var value string
    err := db.conn.QueryRow("SELECT value FROM settings WHERE key = ?", key).Scan(&value)
    if err == sql.ErrNoRows {
        return defaultValue
    }
    if err != nil {
        log.Printf("Error getting setting %s: %v", key, err)
        return defaultValue
    }
    return value
}

// Set setting
func (db *DB) SetSetting(key, value string) error {
    _, err := db.conn.Exec(`
        INSERT INTO settings (key, value)
        VALUES (?, ?)
        ON CONFLICT(key) DO UPDATE SET value = excluded.value
    `, key, value)
    if err != nil {
        return fmt.Errorf("set setting %s: %w", key, err)
    }
    return nil
}

// Get boolean setting
func (db *DB) GetBoolSetting(key string, defaultValue bool) bool {
    value := db.GetSetting(key, "")
    if value == "" {
        return defaultValue
    }
    return value == "true" || value == "1"
}

// Get integer setting
func (db *DB) GetIntSetting(key string, defaultValue int) int {
    value := db.GetSetting(key, "")
    if value == "" {
        return defaultValue
    }
    intValue, err := strconv.Atoi(value)
    if err != nil {
        return defaultValue
    }
    return intValue
}
```

### Cleanup Logic Pattern

Auto-cleanup preserves favorites:

```go
func (db *DB) CleanupOldArticles(maxAgeDays int) (int64, error) {
    cutoffDate := time.Now().AddDate(0, 0, -maxAgeDays)

    // IMPORTANT: Delete old articles EXCEPT favorites
    result, err := db.conn.Exec(`
        DELETE FROM articles
        WHERE published_at < ? AND is_favorite = 0
    `, cutoffDate)

    if err != nil {
        return 0, fmt.Errorf("cleanup articles: %w", err)
    }

    // Run VACUUM to reclaim space
    _, _ = db.conn.Exec("VACUUM")

    return result.RowsAffected()
}
```

**Critical**: Always exclude favorites (`is_favorite = 0`) in cleanup queries.

### Concurrent Processing Pattern

Use goroutines for parallel operations with proper error handling:

```go
func (f *Fetcher) FetchFeeds(feeds []models.Feed) map[int]error {
    errors := make(map[int]error)
    var mu sync.Mutex
    var wg sync.WaitGroup

    // Limit concurrent fetches
    semaphore := make(chan struct{}, 5) // Max 5 concurrent

    for _, feed := range feeds {
        wg.Add(1)
        go func(feed models.Feed) {
            defer wg.Done()

            // Acquire semaphore
            semaphore <- struct{}{}
            defer func() { <-semaphore }()

            // Fetch with timeout
            ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
            defer cancel()

            err := f.FetchFeed(ctx, feed)
            if err != nil {
                mu.Lock()
                errors[feed.ID] = err
                mu.Unlock()
            }
        }(feed)
    }

    wg.Wait()
    return errors
}
```

**Key Points**:

- Use `sync.WaitGroup` to wait for goroutines
- Use semaphore to limit concurrency
- Use `sync.Mutex` for shared state
- Always use context with timeout
- Capture loop variables properly

### Script Execution Pattern

Execute scripts safely with timeout and path validation:

```go
func (e *ScriptExecutor) ExecuteScript(ctx context.Context, scriptPath string) (*gofeed.Feed, error) {
    // Construct full path
    fullPath := filepath.Join(e.scriptsDir, scriptPath)
    fullPath = filepath.Clean(fullPath)
    cleanScriptsDir := filepath.Clean(e.scriptsDir)

    // Security: prevent directory traversal
    relPath, err := filepath.Rel(cleanScriptsDir, fullPath)
    if err != nil || strings.HasPrefix(relPath, "..") {
        return nil, fmt.Errorf("invalid script path: must be within scripts directory")
    }

    // Create context with timeout
    execCtx, cancel := context.WithTimeout(ctx, 30*time.Second)
    defer cancel()

    // Determine command based on extension
    var cmd *exec.Cmd
    ext := strings.ToLower(filepath.Ext(fullPath))

    switch ext {
    case ".py":
        pythonCmd := "python3"
        if runtime.GOOS == "windows" {
            pythonCmd = "python"
        }
        cmd = exec.CommandContext(execCtx, pythonCmd, fullPath)
    case ".sh":
        if runtime.GOOS == "windows" {
            return nil, fmt.Errorf("shell scripts not supported on Windows")
        }
        cmd = exec.CommandContext(execCtx, "bash", fullPath)
    case ".js":
        cmd = exec.CommandContext(execCtx, "node", fullPath)
    default:
        cmd = exec.CommandContext(execCtx, fullPath)
    }

    // Set working directory
    cmd.Dir = e.scriptsDir

    // Capture output
    var stdout, stderr bytes.Buffer
    cmd.Stdout = &stdout
    cmd.Stderr = &stderr

    // Execute
    if err := cmd.Run(); err != nil {
        if stderr.Len() > 0 {
            return nil, fmt.Errorf("script failed: %v, stderr: %s", err, stderr.String())
        }
        return nil, fmt.Errorf("script failed: %v", err)
    }

    // Parse output as RSS feed
    parser := gofeed.NewParser()
    feed, err := parser.ParseString(stdout.String())
    if err != nil {
        return nil, fmt.Errorf("parse feed output: %w", err)
    }

    return feed, nil
}
```

**Security Checklist**:

- ✅ Path validation to prevent directory traversal
- ✅ Timeout enforcement (30 seconds)
- ✅ Working directory restriction
- ✅ No shell command concatenation
- ✅ Proper error handling with stderr capture

### Input Validation Pattern

Always validate user inputs, especially URLs and file paths:

```go
// Validate feed URL
func validateFeedURL(urlStr string) error {
    u, err := url.Parse(urlStr)
    if err != nil {
        return fmt.Errorf("invalid URL: %w", err)
    }

    if u.Scheme != "http" && u.Scheme != "https" {
        return errors.New("URL must use HTTP or HTTPS")
    }

    if u.Host == "" {
        return errors.New("URL must have a host")
    }

    return nil
}

// Validate file path to prevent directory traversal
func validateFilePath(baseDir, filePath string) error {
    cleanPath := filepath.Clean(filePath)
    cleanBase := filepath.Clean(baseDir)

    if !strings.HasPrefix(cleanPath, cleanBase) {
        return errors.New("invalid file path: path traversal detected")
    }

    return nil
}
```

### HTTP Handler Pattern

Standard HTTP handler with JSON response:

```go
func (h *Handler) HandleGetArticles(w http.ResponseWriter, r *http.Request) {
    // Parse query parameters
    feedIDStr := r.URL.Query().Get("feed_id")
    feedID, err := strconv.Atoi(feedIDStr)
    if err != nil {
        http.Error(w, "invalid feed_id", http.StatusBadRequest)
        return
    }

    // Call service layer
    articles, err := h.DB.GetArticles(feedID)
    if err != nil {
        log.Printf("Error getting articles: %v", err)
        http.Error(w, "internal server error", http.StatusInternalServerError)
        return
    }

    // Return JSON response
    w.Header().Set("Content-Type", "application/json")
    if err := json.NewEncoder(w).Encode(articles); err != nil {
        log.Printf("Error encoding response: %v", err)
    }
}
```

**Key Points**:

- Validate inputs from query params/body
- Return appropriate HTTP status codes
- Set proper Content-Type header
- Log errors (don't expose to client)
- Use `http.Error` for error responses

## Frontend Patterns (Vue)

### Vue Component Structure

#### Basic Component Pattern

```vue
<script setup lang="ts">
import { ref, computed, onMounted, onUnmounted } from 'vue';
import { useAppStore } from '@/stores/app';
import { useI18n } from 'vue-i18n';

// Props with TypeScript
interface Props {
  article: Article;
  isActive?: boolean;
}

const props = withDefaults(defineProps<Props>(), {
  isActive: false
});

// Emits declaration
const emit = defineEmits<{
  update: [article: Article];
  delete: [id: number];
}>();

// Store and i18n
const store = useAppStore();
const { t } = useI18n();

// Reactive state
const isLoading = ref(false);
const items = ref<Article[]>([]);

// Computed properties
const filteredItems = computed(() =>
  items.value.filter(item => !item.isRead)
);

// Methods
async function loadData() {
  isLoading.value = true;
  try {
    const response = await fetch('/api/articles');
    items.value = await response.json();
  } catch (error) {
    console.error('Failed to load:', error);
    window.showToast(t('errorLoading'), 'error');
  } finally {
    isLoading.value = false;
  }
}

// Lifecycle
onMounted(() => {
  loadData();
});

onUnmounted(() => {
  // Cleanup timers, listeners, etc.
});
</script>

<template>
  <div class="component-container">
    <!-- Loading state -->
    <div v-if="isLoading" class="loading">
      {{ t('loading') }}
    </div>

    <!-- Empty state -->
    <div v-else-if="items.length === 0" class="empty">
      {{ t('noItems') }}
    </div>

    <!-- Content -->
    <div v-else class="items-list">
      <div
        v-for="item in filteredItems"
        :key="item.id"
        class="item"
        :class="{ 'active': item.id === props.article?.id }"
        @click="emit('update', item)"
      >
        {{ item.title }}
      </div>
    </div>
  </div>
</template>

<style scoped>
.component-container {
  @apply p-4 bg-bg-primary rounded-lg;
}

.item {
  @apply p-3 border border-border rounded cursor-pointer transition-colors;
}

.item:hover {
  @apply bg-bg-secondary;
}

.item.active {
  @apply bg-accent text-white;
}
</style>
```

**Key Points**:

- Use `<script setup>` for cleaner syntax
- Proper TypeScript typing for props and emits
- Separate concerns (state, computed, methods, lifecycle)
- Always use i18n for text (`t()` function)
- Handle loading and empty states

### Composables Pattern

#### Creating a Composable

```typescript
// composables/article/useArticleDetail.ts
import { ref, watch } from 'vue';
import { useI18n } from 'vue-i18n';
import type { Article } from '@/types/models';

export function useArticleDetail() {
  const { t } = useI18n();

  // State
  const article = ref<Article | null>(null);
  const isLoading = ref(false);
  const error = ref<string | null>(null);

  // Methods
  async function loadArticle(id: number) {
    isLoading.value = true;
    error.value = null;

    try {
      const response = await fetch(`/api/articles/${id}`);
      if (!response.ok) {
        throw new Error(`HTTP ${response.status}`);
      }
      article.value = await response.json();
    } catch (e) {
      error.value = e instanceof Error ? e.message : 'Unknown error';
      window.showToast(t('errorLoadingArticle'), 'error');
    } finally {
      isLoading.value = false;
    }
  }

  async function markAsRead(id: number) {
    try {
      await fetch(`/api/articles/${id}/read`, { method: 'POST' });
      if (article.value?.id === id) {
        article.value.isRead = true;
      }
    } catch (e) {
      console.error('Failed to mark as read:', e);
    }
  }

  // Return public API
  return {
    // State
    article,
    isLoading,
    error,

    // Methods
    loadArticle,
    markAsRead,

    // Translation
    t,
  };
}
```

**Key Points**:

- Export a function that returns reactive state and methods
- Include error handling
- Return only what's needed publicly
- Use proper TypeScript types

### Auto-Save Pattern

Debounced auto-save for settings (500ms delay):

```vue
<script setup lang="ts">
import { ref, watch, onUnmounted } from 'vue';

const settings = ref({
  theme: 'light',
  language: 'en',
  autoRefresh: true
});

let saveTimeout: NodeJS.Timeout | null = null;

async function autoSave() {
  try {
    await fetch('/api/settings', {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(settings.value)
    });
    // Apply immediately for better UX
    store.applySettings(settings.value);
  } catch (error) {
    console.error('Auto-save failed:', error);
  }
}

function debouncedAutoSave() {
  if (saveTimeout) clearTimeout(saveTimeout);
  saveTimeout = setTimeout(autoSave, 500);
}

// Watch entire settings object deeply
watch(settings, debouncedAutoSave, { deep: true });

// Cleanup
onUnmounted(() => {
  if (saveTimeout) clearTimeout(saveTimeout);
});
</script>
```

**Key Points**:

- 500ms debounce delay
- Deep watch for nested objects
- Clear timeout on unmount to prevent memory leaks
- Apply settings immediately for better UX

### Settings Component Pattern

**⚠️ CRITICAL PATTERN**: When creating settings components that receive props and emit updates, follow this pattern to avoid reactivity issues.

#### ❌ **WRONG Pattern** (DO NOT USE)

```vue
<script setup lang="ts">
import { ref, watch } from 'vue';

const props = defineProps<{ settings: SettingsData }>();
const emit = defineEmits<{ 'update:settings': [settings: SettingsData] }>();

// ❌ BAD: Creating a local copy that won't sync with prop changes
const localSettings = ref({ ...props.settings });

// ❌ BAD: Watching local copy and emitting
watch(localSettings, (newSettings) => {
  emit('update:settings', { ...newSettings });
}, { deep: true });
</script>

<template>
  <!-- ❌ BAD: v-model bound to localSettings -->
  <input v-model="localSettings.some_field" />

  <!-- ❌ BAD: v-if checking props.settings while v-model uses localSettings -->
  <div v-if="settings.some_enabled">
    <input v-model="localSettings.some_value" />
  </div>
</template>
```

**Problems with this approach**:

1. `localSettings` is a shallow copy that doesn't sync when `props.settings` changes
2. User modifies localSettings → emits to parent → parent updates → **but localSettings doesn't update**
3. v-if conditions checking different data source than v-model causes UI inconsistencies
4. Closing and reopening settings shows stale values

#### ✅ **CORRECT Pattern** (USE THIS)

```vue
<script setup lang="ts">
const props = defineProps<{ settings: SettingsData }>();
const emit = defineEmits<{ 'update:settings': [settings: SettingsData] }>();
</script>

<template>
  <!-- ✅ GOOD: Direct binding with event handlers -->

  <!-- Checkbox/Toggle -->
  <input
    :checked="props.settings.some_enabled"
    type="checkbox"
    class="toggle"
    @change="
      (e) =>
        emit('update:settings', {
          ...props.settings,
          some_enabled: (e.target as HTMLInputElement).checked,
        })
    "
  />

  <!-- Text Input -->
  <input
    :value="props.settings.some_field"
    type="text"
    @input="
      (e) =>
        emit('update:settings', {
          ...props.settings,
          some_field: (e.target as HTMLInputElement).value,
        })
    "
  />

  <!-- Number Input -->
  <input
    :value="props.settings.some_number"
    type="number"
    @input="
      (e) =>
        emit('update:settings', {
          ...props.settings,
          some_number: parseInt((e.target as HTMLInputElement).value) || 0,
        })
    "
  />

  <!-- Select/Dropdown -->
  <select
    :value="props.settings.some_option"
    @change="
      (e) =>
        emit('update:settings', {
          ...props.settings,
          some_option: (e.target as HTMLSelectElement).value,
        })
    "
  >
    <option value="option1">Option 1</option>
    <option value="option2">Option 2</option>
  </select>

  <!-- Textarea -->
  <textarea
    :value="props.settings.some_text"
    @input="
      (e) =>
        emit('update:settings', {
          ...props.settings,
          some_text: (e.target as HTMLTextAreaElement).value,
        })
    "
  />

  <!-- Conditional rendering uses same data source -->
  <div v-if="props.settings.some_enabled">
    <input
      :value="props.settings.some_value"
      type="text"
      @input="
        (e) =>
          emit('update:settings', {
            ...props.settings,
            some_value: (e.target as HTMLInputElement).value,
          })
      "
    />
  </div>
</template>
```

**Benefits of this approach**:

1. ✅ Single source of truth (`props.settings`)
2. ✅ Real-time reactivity - changes immediately reflected
3. ✅ v-if conditions and bindings use same data source
4. ✅ No synchronization issues
5. ✅ Settings persist correctly when closing and reopening

**Reference Components**:

- ✅ `DatabaseSettings.vue` - Correct pattern
- ✅ `AppearanceSettings.vue` - Correct pattern
- ✅ `TranslationSettings.vue` - Fixed (was broken)
- ✅ `UpdateSettings.vue` - Fixed (was broken)
- ✅ `SummarySettings.vue` - Fixed (was broken)
- ✅ `ProxySettings.vue` - Fixed (was broken)

**Common Mistakes to Avoid**:

- ❌ Don't create `localSettings` ref as a copy of props
- ❌ Don't use `v-model` on props-based data (use `:value` + `@input`)
- ❌ Don't mix `v-if="props.settings.x"` with `v-model="localSettings.x"`
- ❌ Don't forget to spread `...props.settings` when emitting updates
- ❌ Don't use `watch()` to sync localSettings with props (just don't use localSettings at all)

## Styling Patterns

### Shared controls and colors

[style.css](../frontend/src/style.css) defines the theme colors and imports [controls.css](../frontend/src/styles/controls.css) and [overlays.css](../frontend/src/styles/overlays.css). Use `--accent-color` for the current article marker, `--accent-fill` for filled actions and `--ui-accent-text` for accent text. The fill and text colors adapt separately in dark mode.

- Use `ModalFooter` for dialog actions. For standalone buttons, use `overlay-button overlay-primary` for the main action and `btn-secondary` for secondary actions.
- Use `input-field` for text inputs and `BaseSelect` for dropdowns. Check the control boundary before hover, the keyboard focus indicator and the disabled state.
- Keep the label and actions in the same `SettingGroup` when a list becomes empty. Set `plain` on the group and use `setting-empty` for the message, as in [RulesTab.vue](../frontend/src/components/modals/settings/rules/RulesTab.vue).
- For a setting with measurements, use `StatusBoxGroup`. Its `visual` slot holds the illustration or meter. Keep the actual values in `statuses` so they remain readable independently of the graphic.

### Multimedia Styling

#### Images

```css
.prose :deep(img) {
  max-width: 100%;
  height: auto;
  border-radius: 0.5rem;
  margin: 1.5em 0;
  cursor: pointer;
  transition: opacity 0.2s;
}

.prose :deep(img:hover) {
  opacity: 0.9;
}
```

#### Reader panels and playback

[ArticleContent.css](../frontend/src/components/article/ArticleContent.css) defines `.reader-panel` and `.reader-panel-heading` for summaries, podcast audio, the full article action and related articles. Keep these controls outside `.prose-content` so article text styles stay scoped to the body.

[ArticleSpeech.vue](../frontend/src/components/article/parts/ArticleSpeech.vue) and [AudioPlayer.vue](../frontend/src/components/article/parts/AudioPlayer.vue) share `.reader-play` and `.reader-slider`. Use a native range input with a localized accessible name and value. Speech uses sentence positions and audio uses elapsed time. Keep the slider's keyboard events local to prevent article shortcuts from firing.

#### Video Players

```css
.prose :deep(video) {
  width: 100%;
  height: auto;
  margin: 1.5em 0;
  border-radius: 0.75rem;
  background-color: #000;
  box-shadow: 0 4px 6px -1px rgba(0, 0, 0, 0.1);
}
```

#### Embedded Content (iframes)

```css
.prose :deep(iframe) {
  width: 100%;
  aspect-ratio: 16 / 9;
  margin: 1.5em 0;
  border-radius: 0.75rem;
  border: none;
}
```

### Dark Mode Support

Use `:global(.dark-mode)` for dark mode styles:

```vue
<style scoped>
.button {
  background-color: rgba(255, 255, 255, 0.9);
  color: #212529;
}

:global(.dark-mode) .button {
  background-color: rgba(45, 45, 45, 0.9);
  color: #e0e0e0;
}
</style>
```

### Responsive Design

Use Tailwind responsive prefixes:

```html
<div class="p-2 sm:p-4 md:p-6">
  <h1 class="text-lg sm:text-xl md:text-2xl">{{ t('title') }}</h1>
</div>
```

## API Communication

### Frontend API Calls

MrRSS uses direct HTTP fetch (not Wails bindings) for better control.

#### GET Request

```javascript
// Simple GET
const response = await fetch('/api/articles');
const articles = await response.json();

// GET with query parameters
const params = new URLSearchParams({
  feed_id: '123',
  is_read: 'false',
  limit: '50'
});
const response = await fetch(`/api/articles?${params}`);
const articles = await response.json();
```

#### POST Request

```javascript
// POST with JSON body
await fetch('/api/settings', {
  method: 'POST',
  headers: { 'Content-Type': 'application/json' },
  body: JSON.stringify(settingsObject)
});

// POST without body
await fetch(`/api/articles/${id}/read`, {
  method: 'POST'
});
```

#### Error Handling

```javascript
try {
  const response = await fetch('/api/feeds');

  if (!response.ok) {
    throw new Error(`HTTP ${response.status}`);
  }

  const feeds = await response.json();
  // Process feeds...

} catch (error) {
  console.error('API call failed:', error);
  window.showToast(t('apiError'), 'error');
}
```

### Progress Tracking

For long-running operations (e.g., feed refresh):

```javascript
// Start operation
await fetch('/api/refresh', { method: 'POST' });

// Poll for progress
const pollInterval = setInterval(async () => {
  const response = await fetch('/api/progress');
  const data = await response.json();

  // Update progress
  progress.value = Math.round((data.current / data.total) * 100);

  // Check if complete
  if (!data.is_running) {
    clearInterval(pollInterval);
    // Refresh UI data
    await loadArticles();
  }
}, 500); // Poll every 500ms
```

### Backend HTTP Handlers

Standard pattern for HTTP handlers:

```go
func (h *Handler) HandleGetArticles(w http.ResponseWriter, r *http.Request) {
    // Parse query parameters
    feedIDStr := r.URL.Query().Get("feed_id")
    feedID, err := strconv.Atoi(feedIDStr)
    if err != nil {
        http.Error(w, "invalid feed_id", http.StatusBadRequest)
        return
    }

    // Call service/database
    articles, err := h.DB.GetArticles(feedID)
    if err != nil {
        log.Printf("Error: %v", err)
        http.Error(w, "internal error", http.StatusInternalServerError)
        return
    }

    // Return JSON
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(articles)
}
```

### API Endpoints

#### Articles

- `GET /api/articles` - List articles (with filters)
- `GET /api/articles/:id` - Get single article
- `POST /api/articles/:id/read` - Mark as read
- `POST /api/articles/:id/favorite` - Toggle favorite

#### Feeds

- `GET /api/feeds` - List all feeds
- `POST /api/feeds` - Add new feed
- `PUT /api/feeds/:id` - Update feed
- `DELETE /api/feeds/:id` - Delete feed
- `POST /api/feeds/:id/refresh` - Refresh single feed
- `POST /api/refresh` - Refresh all feeds

#### Settings

- `GET /api/settings` - Get all settings
- `POST /api/settings` - Save settings

#### Discovery

- `POST /api/discovery/single` - Discover from URL
- `POST /api/discovery/batch` - Batch discovery
- `GET /api/discovery/progress` - Get discovery progress

#### Media

- `GET /api/media/proxy` - Proxy cached media content

#### Window

- `GET /api/window/state` - Get saved window state
- `POST /api/window/state` - Save window state

#### Summary

- `POST /api/summary` - Generate article summary

#### Translation

- `POST /api/translate` - Translate text
