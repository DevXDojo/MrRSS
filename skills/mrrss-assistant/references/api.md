# MrRSS API Reference

Generated from `docs/SERVER_MODE/swagger.json`. Regenerate with:

```bash
python skills/mrrss-assistant/scripts/generate_api_reference.py docs/SERVER_MODE/swagger.json skills/mrrss-assistant/references/api.md
```

- API version: `1.4.7`
- API root: `{base_url}/api`
- Endpoint paths below are relative to the API root unless they already start with `/api/`.

## Usage Notes

- Use `GET` endpoints freely for inspection.
- Ask before `DELETE`, bulk updates, cache clearing, or settings changes.
- Send JSON request bodies with `Content-Type: application/json` unless an endpoint describes file upload.
- For cancellable chat, first create a session with `POST /api/ai/chat/session/create` and use the returned `id` as `session_id` in `POST /api/ai-chat`, together with a fresh `request_id` (at most 128 bytes; a UUID is recommended).
- Stop that generation with `POST /api/ai-chat/cancel` and the same `session_id` and `request_id`. Cancellation is idempotent, including before generation starts or after it finishes. Use a new request ID for the next message; cancelled or completed IDs are retained briefly to reject delayed replays.
- Redact credentials and API keys from user-facing output.

## Ai

### `DELETE /ai/chat/message/delete`

Delete chat message

Parameters:
  - `message_id` (query, required): Message ID

### `GET /ai/chat/messages`

List chat messages

Parameters:
  - `session_id` (query, required): Session ID

### `DELETE /ai/chat/session`

Delete chat session

Parameters:
  - `session_id` (query, required): Session ID

### `GET /ai/chat/session`

Get chat session

Parameters:
  - `session_id` (query, required): Session ID

### `PUT /ai/chat/session`

Update chat session

Parameters:
  - `session_id` (query, required): Session ID
  - `request` (body, required): Update request (title)

Request body: see the Swagger schema for full field details.

### `POST /ai/chat/session/create`

Create chat session

Parameters:
  - `request` (body, required): Session creation request (article_id, title)

Request body: see the Swagger schema for full field details.

### `GET /ai/chat/sessions`

List chat sessions

Parameters:
  - `article_id` (query, required): Article ID

### `DELETE /ai/chat/sessions/delete-all`

Delete all chat sessions

### `GET /ai/profiles`

List AI profiles

### `POST /ai/profiles`

Create AI profile

Parameters:
  - `request` (body, required): Profile data

Request body: see the Swagger schema for full field details.

### `POST /ai/profiles/test-all`

Test all AI profiles

### `POST /ai/profiles/test-config`

Test AI configuration without saving

Parameters:
  - `request` (body, required): Configuration to test

Request body: see the Swagger schema for full field details.

### `DELETE /ai/profiles/{id}`

Delete AI profile

Parameters:
  - `id` (path, required): Profile ID

### `GET /ai/profiles/{id}`

Get AI profile

Parameters:
  - `id` (path, required): Profile ID

### `PUT /ai/profiles/{id}`

Update AI profile

Parameters:
  - `id` (path, required): Profile ID
  - `request` (body, required): Profile data

Request body: see the Swagger schema for full field details.

### `POST /ai/profiles/{id}/default`

Set default AI profile

Parameters:
  - `id` (path, required): Profile ID

### `POST /ai/profiles/{id}/test`

Test AI profile

Parameters:
  - `id` (path, required): Profile ID

### `POST /ai/reading-report`

Generate AI reading report

Parameters:
  - `request` (body, required): Selected articles, optional profile and focus

Request body: see the Swagger schema for full field details.

### `POST /ai/reading-report/preview`

Preview reading report sources

Parameters:
  - `request` (body, required): Selected article IDs

Request body: see the Swagger schema for full field details.

### `POST /ai/test`

Test AI configuration

### `GET /ai/test/info`

Get AI test info

## Articles

### `GET /articles`

Get articles with filtering

Parameters:
  - `filter` (query, optional): Filter: 'all', 'unread', 'favorite', 'read_later'
  - `feed_id` (query, optional): Filter by feed ID
  - `feed_ids` (query, optional): Comma-separated feed IDs (overrides feed_id)
  - `include_original_summary` (query, optional): Include the description supplied by the feed
  - `id` (query, optional): Look up one article as a one-item list, independent of filters and pagination
  - `category` (query, optional): Filter by category name
  - `only_unread` (query, optional): Filter for only unread articles
  - `sort_order` (query, optional): Publication order: newest or oldest
  - `group_by` (query, optional): Group articles by feed before pagination
  - `page` (query, optional): Page number (default: 1)
  - `limit` (query, optional): Items per page (default: 50, max: 500)

### `POST /articles/cleanup`

Cleanup unimportant articles

### `POST /articles/cleanup-content`

Cleanup article content cache

### `POST /articles/clear-read-later`

Clear read-later list

### `DELETE /articles/clear-summaries`

Clear all summaries

### `POST /articles/clear-translations`

Clear all translations

### `GET /articles/content`

Get article content

Parameters:
  - `id` (query, required): Article ID

### `GET /articles/content-cache-info`

Get article content cache info

### `POST /articles/export/notion`

Export article to Notion

Parameters:
  - `request` (body, required): Article export request

Request body: see the Swagger schema for full field details.

### `POST /articles/export/obsidian`

Export article to Obsidian

Parameters:
  - `request` (body, required): Article export request

Request body: see the Swagger schema for full field details.

### `POST /articles/export/zotero`

Export article to Zotero

Parameters:
  - `request` (body, required): Article export request

Request body: see the Swagger schema for full field details.

### `GET /articles/extract-images`

Extract all images from article

Parameters:
  - `id` (query, required): Article ID

### `POST /articles/favorite`

Toggle article favorite status with immediate FreshRSS sync

Parameters:
  - `id` (query, required): Article ID

### `POST /articles/fetch-full`

Fetch full article content

Parameters:
  - `id` (query, required): Article ID

### `POST /articles/filter`

Get filtered articles

Parameters:
  - `request` (body, required): Filter criteria

Request body: see the Swagger schema for full field details.

### `GET /articles/filter-counts`

Get filter-specific feed counts

### `GET /articles/images`

Get image gallery articles

Parameters:
  - `feed_id` (query, optional): Filter by feed ID
  - `category` (query, optional): Filter by category name
  - `only_unread` (query, optional): Filter for only unread articles
  - `media_type` (query, optional): Filter by media type: all, images, or videos
  - `sort_order` (query, optional): Publication order: newest or oldest
  - `page` (query, optional): Page number (default: 1)
  - `limit` (query, optional): Items per page (default: 50)

### `POST /articles/mark-all-read`

Mark all articles as read

Parameters:
  - `feed_id` (query, optional): Mark all as read for specific feed ID
  - `category` (query, optional): Mark all as read for specific category

### `POST /articles/mark-relative`

Mark articles relative to reference article

Parameters:
  - `id` (query, required): Reference article ID
  - `direction` (query, required): Direction: 'above' for newer articles, 'below' for older articles
  - `feed_id` (query, optional): Optional: only mark articles from this feed
  - `category` (query, optional): Optional: only mark articles from this category

### `POST /articles/read`

Mark article as read/unread with immediate FreshRSS sync

Parameters:
  - `id` (query, required): Article ID
  - `read` (query, required): Read status: 'true', '1', 'false', or '0'

### `POST /articles/read-batch`

Mark selected articles as read or unread

Parameters:
  - `request` (body, required): Selected article IDs and target read state

Request body: see the Swagger schema for full field details.

### `POST /articles/reload-content`

Reload article content

Parameters:
  - `id` (query, required): Article ID

### `GET /articles/search`

Search local articles

Parameters:
  - `q` (query, required): Search query

### `POST /articles/status-batch`

Update selected article favorites or read-later state

Parameters:
  - `request` (body, required): Article IDs, status (favorite or read_later), and target boolean value

Request body: see the Swagger schema for full field details.

### `POST /articles/summarize`

Summarize article

Parameters:
  - `request` (body, required): Summarize request (article_id, length, content)

Request body: see the Swagger schema for full field details.

### `POST /articles/toggle-hide`

Toggle article hidden status

Parameters:
  - `id` (query, required): Article ID

### `POST /articles/toggle-read-later`

Toggle article read-later status

Parameters:
  - `id` (query, required): Article ID

### `POST /articles/translate`

Translate article title

Parameters:
  - `request` (body, required): Translation request (article_id, title, target_language)

Request body: see the Swagger schema for full field details.

### `POST /articles/translate-text`

Translate text

Parameters:
  - `request` (body, required): Translation request (text, target_language)

Request body: see the Swagger schema for full field details.

### `GET /articles/unread-counts`

Get unread counts

## Feeds

### `GET /feeds`

Get all feeds

### `POST /feeds/add`

Add a new feed

Parameters:
  - `request` (body, required): Feed details

Request body: see the Swagger schema for full field details.

### `POST /feeds/batch`

Update multiple subscriptions

Parameters:
  - `request` (body, required): Subscription IDs, action and optional category or tag IDs

Request body: see the Swagger schema for full field details.

### `POST /feeds/category`

Dissolve a category or unsubscribe its feeds

Parameters:
  - `request` (body, required): category and action (dissolve or unsubscribe)

Request body: see the Swagger schema for full field details.

### `GET /feeds/content-options`

Get feed content extraction settings

Parameters:
  - `id` (query, required): Feed ID

### `POST /feeds/content-options`

Save feed content extraction settings

Parameters:
  - `id` (query, required): Feed ID
  - `options` (body, required): Extraction settings

Request body: see the Swagger schema for full field details.

### `POST /feeds/delete`

Delete a feed

Parameters:
  - `id` (query, required): Feed ID

### `POST /feeds/discover`

Discover blogs from feed

Parameters:
  - `request` (body, required): Discovery request (feed_id)

Request body: see the Swagger schema for full field details.

### `POST /feeds/discover-all`

Discover feeds from all subscriptions

### `POST /feeds/discover-all/clear`

Clear batch discovery state

### `GET /feeds/discover-all/progress`

Get batch discovery progress

### `POST /feeds/discover-all/start`

Start batch discovery

### `POST /feeds/discover/clear`

Clear single discovery state

### `GET /feeds/discover/progress`

Get single discovery progress

### `POST /feeds/discover/start`

Start single feed discovery

Parameters:
  - `request` (body, required): Discovery request (feed_id)

Request body: see the Swagger schema for full field details.

### `POST /feeds/refresh`

Refresh a single feed

Parameters:
  - `id` (query, required): Feed ID
  - `reset_read` (query, optional): Reset existing visible articles to unread before refreshing

### `POST /feeds/reorder`

Reorder a feed

Parameters:
  - `request` (body, required): Reorder details (feed_id, category, position)

Request body: see the Swagger schema for full field details.

### `POST /feeds/test-imap`

Test IMAP connection

Parameters:
  - `request` (body, required): IMAP connection test (email_imap_server, email_imap_port, email_username, email_password, email_folder)

Request body: see the Swagger schema for full field details.

### `POST /feeds/update`

Update a feed

Parameters:
  - `request` (body, required): Feed update details

Request body: see the Swagger schema for full field details.

## Rules

### `POST /rules/apply`

Apply rule to articles

Parameters:
  - `rule` (body, required): Rule definition (conditions and actions)

Request body: see the Swagger schema for full field details.

## Saved Filters

### `GET /saved-filters`

Create a new saved filter

Parameters:
  - `request` (body, required): Filter details

Request body: see the Swagger schema for full field details.

### `POST /saved-filters`

Create a new saved filter

Parameters:
  - `request` (body, required): Filter details

Request body: see the Swagger schema for full field details.

### `DELETE /saved-filters/filter`

Delete a saved filter

Parameters:
  - `id` (query, required): Filter ID
  - `request` (body, required): Updated filter details
  - `id` (query, required): Filter ID

Request body: see the Swagger schema for full field details.

### `PUT /saved-filters/filter`

Delete a saved filter

Parameters:
  - `id` (query, required): Filter ID
  - `request` (body, required): Updated filter details
  - `id` (query, required): Filter ID

Request body: see the Swagger schema for full field details.

### `POST /saved-filters/reorder`

Reorder saved filters

Parameters:
  - `request` (body, required): Filters with updated positions

Request body: see the Swagger schema for full field details.

## Statistics

### `DELETE /statistics`

Reset all statistics

### `GET /statistics`

Get statistics

Parameters:
  - `period` (query, optional): Time period
  - `offset` (query, optional): Period offset for navigation (e.g., -1 for previous, 1 for next)
  - `start_date` (query, optional): Start date (YYYY-MM-DD format, required for period=custom)
  - `end_date` (query, optional): End date (YYYY-MM-DD format, required for period=custom)

### `GET /statistics/all-time`

Get all-time statistics

### `GET /statistics/available-months`

Get available months

## Tags

### `GET /tags`

List or create tags

Parameters:
  - `request` (body, optional): Tag details (for POST)

Request body: see the Swagger schema for full field details.

### `POST /tags`

List or create tags

Parameters:
  - `request` (body, optional): Tag details (for POST)

Request body: see the Swagger schema for full field details.

### `POST /tags/delete`

Delete a tag

Parameters:
  - `request` (body, required): Tag ID to delete

Request body: see the Swagger schema for full field details.

### `POST /tags/reorder`

Reorder a tag

Parameters:
  - `request` (body, required): Tag ID and new position

Request body: see the Swagger schema for full field details.

### `POST /tags/update`

Update a tag

Parameters:
  - `request` (body, required): Tag update details (id, name, color, position)

Request body: see the Swagger schema for full field details.

## Translation

### `POST /translation/test-custom`

Test custom translation

Parameters:
  - `request` (body, required): Test request

Request body: see the Swagger schema for full field details.

## Ai Chat

### `POST /ai-chat`

AI chat with article

Parameters:
  - `request` (body, required): Chat request (messages, article info)

Request body: see the Swagger schema for full field details.

### `POST /ai-chat/cancel`

Stop AI chat generation

Parameters:
  - `request` (body, required): Request to cancel

Request body: see the Swagger schema for full field details.

## Ai Usage

### `GET /ai-usage`

Get AI usage statistics

### `POST /ai-usage/reset`

Reset AI usage counter

## Browser

### `GET /browser/open`

Open URL in browser

Parameters:
  - `url` (query, optional): URL to open (for GET requests)
  - `request` (body, required): Open URL request (url) (for POST requests)

Request body: see the Swagger schema for full field details.

### `POST /browser/open`

Open URL in browser (server mode)

Parameters:
  - `request` (body, required): Open URL request (url)

Request body: see the Swagger schema for full field details.

## Check Updates

### `GET /check-updates`

Check for updates

## Custom Css

### `GET /custom-css`

Get custom CSS

### `DELETE /custom-css/delete`

Delete custom CSS

### `POST /custom-css/upload`

Upload custom CSS file

Parameters:
  - `file` (formData, required): CSS file to upload

### `POST /custom-css/upload-dialog`

Upload CSS dialog (not available)

## Download Update

### `POST /download-update`

Download update

Parameters:
  - `Authorization` (header, required): Native desktop capability (Bearer token)
  - `request` (body, required): Download request (download_url, asset_name, optional request_id)

Request body: see the Swagger schema for full field details.

### `GET /download-update/progress`

Get update download progress

Parameters:
  - `request_id` (query, required): Download request ID

## Freshrss

### `GET /freshrss/status`

Get reader sync status

### `POST /freshrss/subscription`

Change a reader subscription

Parameters:
  - `request` (body, required):

Request body: see the Swagger schema for full field details.

### `POST /freshrss/sync`

Sync subscriptions and article state

### `POST /freshrss/sync-feed`

Sync a single feed

Parameters:
  - `stream_id` (query, required): Reader stream ID

## Install Update

### `POST /install-update`

Install update

Parameters:
  - `Authorization` (header, required): Native desktop capability (Bearer token)
  - `request` (body, required): Install request (file_path)

Request body: see the Swagger schema for full field details.

## Media

### `POST /media/cleanup`

Cleanup media cache

Parameters:
  - `all` (query, optional): Clean all files (ignores age/size settings)

### `GET /media/info`

Get media cache info

### `GET /media/proxy`

Proxy media file

Parameters:
  - `url` (query, required): Media URL to proxy
  - `referer` (query, optional): Referer URL for hotlink protection
  - `force_cache` (query, optional): Force caching even if globally disabled

## Miniflux

### `GET /miniflux/status`

Get reader sync status

### `POST /miniflux/subscription`

Change a reader subscription

Parameters:
  - `request` (body, required):

Request body: see the Swagger schema for full field details.

### `POST /miniflux/sync`

Sync subscriptions and article state

### `POST /miniflux/sync-feed`

Sync a single feed

Parameters:
  - `stream_id` (query, required): Reader stream ID

## Network

### `POST /network/detect`

Detect network speed

### `GET /network/info`

Get network info

## Opml

### `GET /opml/export`

Export OPML file

### `POST /opml/export-dialog`

Export dialog (not available in server mode)

### `POST /opml/import`

Import OPML file

Parameters:
  - `file` (formData, required): OPML file

### `POST /opml/import-dialog`

Import dialog (not available in server mode)

## Progress

### `GET /progress`

Get fetch progress

### `GET /progress/task-details`

Get task details

## Refresh

### `POST /refresh`

Refresh all feeds

## Rsshub

### `POST /rsshub/add`

Add RSSHub feed

Parameters:
  - `request` (body, required): RSSHub feed details

Request body: see the Swagger schema for full field details.

### `POST /rsshub/test-connection`

Test RSSHub connection

Parameters:
  - `request` (body, required): RSSHub connection details

Request body: see the Swagger schema for full field details.

### `POST /rsshub/transform-url`

Transform RSSHub URL

Parameters:
  - `request` (body, required): RSSHub URL to transform (rsshub:// protocol)

Request body: see the Swagger schema for full field details.

### `POST /rsshub/validate-route`

Validate RSSHub route

Parameters:
  - `request` (body, required): Route to validate

Request body: see the Swagger schema for full field details.

## Scripts

### `GET /scripts/dir`

Get scripts directory path

### `GET /scripts/list`

List available scripts

### `POST /scripts/open`

Open scripts directory

## Version

### `GET /version`

Get application version

## Webpage

### `GET /webpage/proxy`

Proxy webpage content

Parameters:
  - `url` (query, required): Webpage URL to proxy

### `GET /webpage/resource`

Proxy webpage resource

Parameters:
  - `url` (query, required): Resource URL to proxy
  - `referer` (query, required): Referer URL for the webpage

## Window

### `POST /window/save`

Save window state

Parameters:
  - `state` (body, required): Window state to save

Request body: see the Swagger schema for full field details.

### `GET /window/state`

Get window state
