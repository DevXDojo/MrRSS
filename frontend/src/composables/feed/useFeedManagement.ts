/**
 * Composable for feed management operations in settings
 */
import { useI18n } from 'vue-i18n';
import { useAppStore } from '@/stores/app';
import type { Feed } from '@/types/models';

export function useFeedManagement() {
  const { t } = useI18n();
  const store = useAppStore();

  /**
   * Import OPML file using dialog
   */
  async function handleImportOPML() {
    try {
      console.log('Starting OPML import dialog...');
      const response = await fetch('/api/opml/import-dialog', {
        method: 'POST',
      });

      if (!response.ok) {
        // Handle HTTP error responses
        const errorData = await response.json().catch(() => ({ error: 'Unknown error' }));
        throw new Error(errorData.error || 'Import failed');
      }

      const result = await response.json();

      if (result.status === 'cancelled') {
        console.log('OPML import cancelled by user');
        return;
      }

      if (result.status === 'success') {
        console.log('OPML import successful:', result);
        window.showToast(t('modal.feed.feedAddedSuccess'), 'success');
        store.fetchFeeds();
        // Start polling for progress as the backend is now fetching articles for imported feeds
        store.pollProgress();
      } else {
        console.error('OPML import failed:', result);
        window.showToast(t('common.errors.addingFeed'), 'error');
      }
    } catch (error) {
      console.error('OPML import network error:', error);
      window.showToast(t('common.errors.addingFeed'), 'error');
    }
  }

  /**
   * Export OPML file using dialog
   */
  async function handleExportOPML() {
    try {
      console.log('Starting OPML export dialog...');
      const response = await fetch('/api/opml/export-dialog', {
        method: 'POST',
      });

      if (!response.ok) {
        // Handle HTTP error responses
        const errorData = await response.json().catch(() => ({ error: 'Unknown error' }));
        throw new Error(errorData.error || 'Export failed');
      }

      const result = await response.json();

      if (result.status === 'cancelled') {
        console.log('OPML export cancelled by user');
        return;
      }

      if (result.status === 'success') {
        console.log('OPML export successful:', result);
        window.showToast(t('modal.opml.exportSuccess'), 'success');
      } else {
        console.error('OPML export failed:', result);
        window.showToast(t('common.errors.unknownError'), 'error');
      }
    } catch (error) {
      console.error('OPML export network error:', error);
      window.showToast(t('common.errors.unknownError'), 'error');
    }
  }

  /**
   * Clean up old articles from database
   */
  async function handleCleanupDatabase() {
    const confirmed = await window.showConfirm({
      title: t('setting.database.cleanDatabaseTitle'),
      message: t('setting.database.cleanDatabaseMessage'),
      confirmText: t('setting.database.clean'),
      cancelText: t('common.cancel'),
      isDanger: true,
    });
    if (!confirmed) return;

    try {
      const res = await fetch('/api/articles/cleanup', { method: 'POST' });
      if (res.ok) {
        const result = await res.json();
        window.showToast(t('modal.feed.articlesDeleted', { count: result.deleted }), 'success');
        store.fetchArticles();
      } else {
        window.showToast(t('common.errors.cleaningDatabase'), 'error');
      }
    } catch (e) {
      console.error('Error cleaning database:', e);
      window.showToast(t('common.errors.cleaningDatabase'), 'error');
    }
  }

  /**
   * Add new feed
   */
  function handleAddFeed() {
    window.dispatchEvent(new CustomEvent('show-add-feed'));
  }

  /**
   * Edit existing feed
   */
  function handleEditFeed(feed: Feed) {
    window.dispatchEvent(new CustomEvent('show-edit-feed', { detail: feed }));
  }

  /**
   * Delete a single feed
   */
  async function handleDeleteFeed(id: number) {
    const confirmed = await window.showConfirm({
      title: t('modal.feed.deleteFeedTitle'),
      message: t('modal.feed.deleteFeedMessage'),
      confirmText: t('common.delete'),
      cancelText: t('common.cancel'),
      isDanger: true,
    });
    if (!confirmed) return;

    await fetch(`/api/feeds/delete?id=${id}`, { method: 'POST' });
    store.fetchFeeds();
    window.showToast(t('modal.feed.feedDeletedSuccess'), 'success');
  }

  return {
    handleImportOPML,
    handleExportOPML,
    handleCleanupDatabase,
    handleAddFeed,
    handleEditFeed,
    handleDeleteFeed,
  };
}
