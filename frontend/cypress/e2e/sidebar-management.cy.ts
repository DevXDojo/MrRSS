/// <reference types="cypress" />

function setup(savedState: Record<string, string> = {}, unreadTotal = 13) {
  const settings: Record<string, string> = {
    language: 'en-US',
    theme: 'light',
    layout_mode: 'normal',
    default_view_mode: 'rendered',
    translation_enabled: 'false',
    summary_enabled: 'false',
    full_text_fetch_enabled: 'false',
    update_check_enabled: 'false',
    shortcuts_enabled: 'true',
    image_gallery_enabled: 'true',
    show_unread_counts: 'true',
    sidebar_sort_mode: 'manual',
    sidebar_category_order: '[]',
    sidebar_pinned_items: '[]',
    rules: '[]',
  };
  const feeds = [
    {
      id: 1,
      title: 'One feed',
      category: 'Alpha/One',
      position: 0,
      latest_article_time: '2026-09-01T00:00:00Z',
    },
    {
      id: 2,
      title: 'Two feed',
      category: 'Alpha/Two',
      position: 0,
      latest_article_time: '2026-09-02T00:00:00Z',
    },
    {
      id: 3,
      title: 'Beta feed',
      category: 'Beta',
      position: 0,
      latest_article_time: '2026-09-03T00:00:00Z',
    },
    {
      id: 4,
      title: 'Zulu feed',
      category: 'Zulu',
      position: 0,
      latest_article_time: '2026-09-04T00:00:00Z',
    },
    {
      id: 5,
      title: 'Other feed',
      category: 'Alpha/One',
      position: 1,
      latest_article_time: '2026-09-01T00:00:00Z',
    },
  ].map((feed) => ({ ...feed, url: `https://example.com/feed/${feed.id}` }));
  cy.intercept('/api/**', { statusCode: 200, body: {} });
  cy.intercept('GET', '/api/settings', (req) => req.reply(settings));
  cy.intercept('POST', '/api/settings', (req) => {
    Object.assign(settings, req.body);
    req.reply({ success: true });
  }).as('saveSettings');
  cy.intercept('GET', '/api/feeds', (req) => req.reply(feeds)).as('feeds');
  cy.intercept('GET', '/api/tags', []);
  cy.intercept('GET', '/api/articles/images*', []);
  cy.intercept('GET', '/api/saved-filters', []);
  cy.intercept({ method: 'GET', pathname: '/api/articles' }, (req) =>
    req.reply([
      {
        id: 1,
        feed_id: 1,
        feed_title: 'One feed',
        title: 'Read favorite',
        url: 'https://example.com/article',
        published_at: '2026-09-01T00:00:00Z',
        is_read: true,
        is_favorite: true,
        is_hidden: false,
        is_read_later: false,
      },
    ])
  ).as('articles');
  cy.intercept('GET', '/api/articles/unread-counts', {
    total: unreadTotal,
    feed_counts: { 1: 1, 2: 2, 3: 7, 4: 3 },
  });
  cy.intercept('GET', '/api/articles/filter-counts', {
    favorites: { 1: 2, 5: 1 },
    favorites_unread: {},
    unread: { 1: 1, 2: 2, 3: 7, 4: 3 },
  });
  cy.intercept('GET', '/api/articles/content*', { content: '<p>Saved article</p>', cached: true });
  cy.intercept('GET', '/api/progress', { is_running: false });
  cy.intercept('POST', '/api/feeds/reorder', { statusCode: 200, body: {} }).as('reorderFeed');
  cy.intercept('POST', '/api/feeds/category', { statusCode: 200, body: { affected: 1 } }).as(
    'categoryAction'
  );
  cy.visit('/', {
    onBeforeLoad(win) {
      win.localStorage.setItem('FeedListPinned', 'true');
      win.localStorage.setItem('FeedListExpanded', 'true');
      win.localStorage.setItem('showOnlyUnread', 'true');
      Object.entries(savedState).forEach(([key, value]) => win.localStorage.setItem(key, value));
    },
  });
  cy.wait(['@feeds', '@articles']);
  cy.get('.categories-list').should(
    savedState.FeedListExpanded === 'false' ? 'not.exist' : 'be.visible'
  );
}
const header = (path: string) =>
  `.category-container[data-category-path="${path}"] > .category-header`;
const roots = '.categories-list > .category-container';

function drag(source: string, target: string, before = true) {
  cy.window().then((win) => {
    const from = win.document.querySelector(source)!;
    const to = win.document.querySelector(target)!;
    expect(from, source).not.to.be.null;
    expect(to, target).not.to.be.null;
    const transfer = new win.DataTransfer();
    from.dispatchEvent(
      new win.DragEvent('dragstart', { bubbles: true, cancelable: true, dataTransfer: transfer })
    );
    const rect = to.getBoundingClientRect();
    const options = {
      bubbles: true,
      cancelable: true,
      dataTransfer: transfer,
      clientX: rect.left + 8,
      clientY: before ? rect.top + 2 : rect.bottom - 2,
    };
    to.dispatchEvent(new win.DragEvent('dragover', options));
    to.dispatchEvent(new win.DragEvent('drop', options));
    from.dispatchEvent(new win.DragEvent('dragend', { bubbles: true, dataTransfer: transfer }));
  });
}

describe('Sidebar and subscription management', () => {
  it('shows an inline search icon and keeps feed filtering and editing accessible', () => {
    setup();
    const searchInput = '.feed-drawer-wrapper input[placeholder="Search feeds..."]';
    cy.get(searchInput).parent().find('.list-search-icon svg').should('be.visible');
    cy.get('[data-search-input]').should('have.attr', 'placeholder', 'Search articles...');
    cy.get(searchInput).type('Beta feed');
    cy.get(roots).should('have.length', 1).and('have.attr', 'data-category-path', 'Beta');
    cy.get(searchInput).parent().find('button[aria-label="Clear"]').click();
    cy.get(roots).should('have.length.greaterThan', 1);
    cy.get('button[title="Edit"]').click().should('have.attr', 'title', 'Done');
  });

  it('keeps feed source tabs and advanced options usable at phone width', () => {
    cy.viewport(390, 800);
    setup({ FeedListExpanded: 'false' });
    cy.get('button[title="Toggle Sidebar"]').click();
    cy.contains('.drawer-actions button', 'Add Feed').click();
    const tabs = '.feed-form [role="tab"]';
    cy.get(tabs).first().focus().type('{rightarrow}');
    cy.get(tabs).eq(1).should('be.focused').and('have.attr', 'aria-selected', 'true');
    cy.get(tabs).eq(1).type('{leftarrow}');
    cy.get('.feed-url-row').should(($row) => {
      const field = $row.find('input')[0].getBoundingClientRect();
      const preview = $row.find('button')[0].getBoundingClientRect();
      expect(preview.top).to.be.greaterThan(field.bottom);
    });
    cy.get('.feed-advanced-toggle button').click().should('have.attr', 'aria-expanded', 'true');
    cy.get('.advanced-settings').should('be.visible');
    cy.get('.feed-form').should(($form) => {
      expect($form[0].scrollWidth).to.be.at.most($form[0].clientWidth);
    });
  });

  it('highlights only the selected folder at any nesting level', () => {
    setup();
    cy.get(header('Alpha/One')).click().should('have.class', 'active');
    cy.get(header('Alpha')).should('not.have.class', 'active');
    cy.get(header('Beta')).click().should('have.class', 'active');
    cy.get(header('Alpha/One')).should('not.have.class', 'active');
  });

  it('persists root and nested category drag order without moving their feeds', () => {
    setup();
    cy.get('button[title="Edit"]').click();
    drag(`${header('Beta')}[draggable="true"]`, header('Alpha'));
    cy.wait('@saveSettings').its('request.body.sidebar_category_order').should('contain', 'Beta');
    cy.get(roots).first().should('have.attr', 'data-category-path', 'Beta');
    drag(`${header('Alpha/Two')}[draggable="true"]`, header('Alpha/One'));
    cy.wait('@saveSettings');
    cy.get('.category-container[data-category-path="Alpha"] > .feeds-list > .category-container')
      .first()
      .should('have.attr', 'data-category-path', 'Alpha/Two');
    cy.reload();
    cy.get(roots).first().should('have.attr', 'data-category-path', 'Beta');
    cy.get('.category-container[data-category-path="Alpha/Two"] [data-feed-id="2"]').should(
      'exist'
    );
  });

  it('uses the correct nested folder when dropping a feed over an icon', () => {
    setup();
    cy.get('button[title="Edit"]').click();
    drag('[data-feed-id="5"] .drag-handle', '[data-feed-id="1"] svg');
    cy.wait('@reorderFeed')
      .its('request.body')
      .should('deep.equal', { feed_id: 5, category: 'Alpha/One', position: 0 });
  });

  it('sorts by count and recency while preserving pinned categories', () => {
    setup();
    cy.get('button[aria-label="Sort categories and feeds"]').click();
    cy.contains('button', 'Count: high to low').click();
    cy.wait('@saveSettings');
    cy.get(roots).first().should('have.attr', 'data-category-path', 'Beta');
    cy.get(header('Zulu')).rightclick();
    cy.contains('Pin to top of this level').click();
    cy.wait('@saveSettings');
    cy.get(roots).first().should('have.attr', 'data-category-path', 'Zulu');
    cy.get('button[aria-label="Sort categories and feeds"]').click();
    cy.contains('button', 'Name: A–Z').click();
    cy.wait('@saveSettings');
    cy.get(roots).first().should('have.attr', 'data-category-path', 'Zulu');
    cy.reload();
    cy.get(roots).first().should('have.attr', 'data-category-path', 'Zulu');
    cy.get(header('Zulu')).rightclick();
    cy.contains(/^Unpin$/).click();
    cy.wait('@saveSettings');
    cy.get('button[aria-label="Sort categories and feeds"]').click();
    cy.contains('button', 'Latest article first').click();
    cy.wait('@saveSettings');
    cy.get(roots).first().should('have.attr', 'data-category-path', 'Zulu');
  });

  it('shows total favorite counts and keeps read favorites visible', () => {
    setup();
    cy.get('button[title^="Favorites"]').click();
    cy.get('.smart-activity-bar button[aria-current="page"]')
      .should('have.length', 1)
      .and('have.attr', 'title')
      .and('match', /^Favorites/);
    cy.get(roots).should('have.length', 1);
    cy.get(header('Alpha')).find('.unread-badge').should('have.text', '3');
    cy.get(header('Alpha/One')).find('.unread-badge').should('have.text', '3');
    cy.get('[data-feed-id="1"]').find('.unread-badge').should('have.text', '2');
    cy.get('[data-article-id="1"]').should('contain', 'Read favorite');
    cy.get('button[title="Show only unread"]').should('not.exist');
    cy.get('@articles.all').should((requests) => {
      const favorites = requests.filter((request: any) =>
        request.request.url.includes('filter=favorites')
      );
      expect(favorites).to.have.length.greaterThan(0);
      expect(favorites.at(-1)!.request.url).not.to.contain('only_unread=true');
    });
  });

  it('confirms category scope before dissolving or unsubscribing', () => {
    setup();
    cy.get(header('Beta')).rightclick();
    cy.contains('Dissolve category').click();
    cy.contains('Keep all 1 subscriptions').should('be.visible');
    cy.contains('button', /^Cancel$/).click();
    cy.get('@categoryAction.all').should('have.length', 0);
    cy.get(header('Beta')).rightclick();
    cy.contains('Unsubscribe category').click();
    cy.contains('including favorites').should('be.visible');
    cy.contains('button', /^Unsubscribe$/).click();
    cy.wait('@categoryAction')
      .its('request.body')
      .should('deep.equal', { category: 'Beta', action: 'unsubscribe' });
  });

  it('imports rule backups without applying them to existing articles and rejects invalid backups', () => {
    setup();
    cy.get('button[title^="Settings"]').click();
    cy.contains('button', /^Rules$/).click();
    cy.intercept('POST', '/api/rules/apply', () => {
      throw new Error('Import must not apply rules to old articles');
    });
    const backup = {
      format: 'mrrss-rules',
      version: 1,
      rules: [
        {
          id: 1,
          name: 'Imported favorites',
          enabled: true,
          conditions: [
            {
              id: 1,
              field: 'article_title',
              value: 'tutorial',
              values: [],
              negate: false,
              operator: 'contains',
            },
          ],
          actions: ['favorite'],
        },
      ],
    };
    cy.get('input[type="file"][accept=".json,application/json"]').selectFile(
      { contents: Cypress.Buffer.from(JSON.stringify(backup)), fileName: 'rules.json' },
      { force: true }
    );
    cy.contains('Append 1 rules').should('be.visible');
    cy.contains('button', /^Confirm$/).click();
    cy.contains('Imported favorites').should('be.visible');
    cy.get('input[type="file"][accept=".json,application/json"]').selectFile(
      { contents: Cypress.Buffer.from('{}'), fileName: 'invalid.json' },
      { force: true }
    );
    cy.contains('Invalid or unsupported MrRSS rules backup').should('be.visible');
    cy.contains('Imported favorites').should('be.visible');
    cy.contains('button', 'Export rules').click();
    cy.readFile('cypress/downloads/mrrss-rules.json')
      .its('rules.0.name')
      .should('equal', 'Imported favorites');
  });

  it('keeps the capped unread count above the labels in the mobile bottom bar', () => {
    cy.viewport(360, 740);
    setup({ FeedListExpanded: 'false' }, 123);
    const all = '.smart-activity-bar button[title^="All Articles"]';
    cy.get('.smart-activity-bar button:visible').should('have.length', 5);
    cy.get(all).should('have.attr', 'aria-current', 'page');
    function checkCount() {
      cy.get(all).should(($button) => {
        const icon = $button.find('svg')[0].getBoundingClientRect();
        const count = $button.find('.activity-count')[0];
        const box = count.getBoundingClientRect();
        const bounds = $button[0].getBoundingClientRect();
        expect(count.textContent?.trim()).to.equal('99+');
        expect(box.top).to.be.at.least(bounds.top);
        expect(box.bottom).to.be.within(icon.top, icon.bottom);
        expect(box.bottom).to.be.lessThan($button.find('.tab-label')[0].getBoundingClientRect().top);
        expect(box.left).to.be.lessThan(icon.right);
        expect(box.right).to.be.greaterThan(icon.right);
        expect(box.bottom).to.be.at.most(bounds.bottom);
        expect(box.left).to.be.at.least(bounds.left);
        expect(box.right).to.be.at.most(bounds.right);
        expect(bounds.bottom).to.be.closeTo(740, 5);
      });
    }
    checkCount();
    const favorites = '.smart-activity-bar button[title^="Favorites"]';
    cy.get(all).then(($all) => {
      const selectedColor = getComputedStyle($all[0]).color;
      cy.get(favorites).should('not.have.css', 'color', selectedColor);
      cy.get(favorites).click();
      cy.get(favorites).should('have.css', 'color', selectedColor);
      cy.get(all).should('not.have.css', 'color', selectedColor);
    });
    cy.get(all).should('not.have.attr', 'aria-current');
    checkCount();
  });

  it('keeps navigation visible with old collapsed preferences and persists one drawer state', () => {
    setup({ ActivityBarCollapsed: 'true', FeedListExpanded: 'false', FeedListPinned: 'true' });
    cy.get('.smart-activity-bar').should('be.visible');
    cy.get('button[title="Collapse Activity Bar"]').should('not.exist');
    cy.get('.edge-toggle-button').should('not.exist');
    cy.get('.smart-activity-bar button[title^="All Articles"]').should('contain', '13');
    cy.get('.smart-activity-bar button[title^="Add Feed"]').should('be.visible');
    cy.get('.smart-activity-bar button[title^="Settings"]').click();
    cy.get('[data-settings-modal="true"]').should('be.visible');
    cy.press(Cypress.Keyboard.Keys.ESC);
    cy.get('[data-settings-modal="true"]').should('not.exist');

    cy.get('button[title^="Expand Feed List"]')
      .should('have.attr', 'aria-expanded', 'false')
      .click();
    cy.get('.feed-drawer-wrapper').should('be.visible').and('have.class', 'pinned');
    cy.get('.feed-drawer-wrapper button[title="Unpin"]').click();
    cy.get('.feed-drawer-wrapper').should('be.visible').and('not.have.class', 'pinned');
    cy.window().then((win) => {
      expect(win.localStorage.getItem('FeedListExpanded')).to.equal('true');
      expect(win.localStorage.getItem('FeedListPinned')).to.equal('false');
    });
    cy.reload();
    cy.get('.feed-drawer-wrapper').should('be.visible').and('not.have.class', 'pinned');
    cy.get('button[title^="Collapse Feed List"]')
      .should('have.attr', 'aria-expanded', 'true')
      .click();
    cy.get('.feed-drawer-wrapper').should('not.exist');
    cy.reload();
    cy.get('.feed-drawer-wrapper').should('not.exist');
    cy.get('button[title^="Expand Feed List"]').click();
    cy.get('.feed-drawer-wrapper').should('not.have.class', 'pinned');
    cy.get('.feed-drawer-wrapper button[title="Pin"]').click();
    cy.get('.feed-drawer-wrapper').should('be.visible').and('have.class', 'pinned');
    cy.get('.feed-drawer-wrapper button[title="Close"]').click();
    cy.get('.feed-drawer-wrapper').should('not.exist');
    cy.window().then((win) => {
      expect(win.localStorage.getItem('FeedListExpanded')).to.equal('false');
      expect(win.localStorage.getItem('FeedListPinned')).to.equal('true');
    });
    cy.get('.smart-activity-bar').should('be.visible');
  });

  it('shares drawer state between mobile reading and gallery controls without hiding navigation', () => {
    cy.viewport(740, 900);
    setup({ ActivityBarCollapsed: 'true', FeedListExpanded: 'false', FeedListPinned: 'false' });
    cy.get('button[title="Toggle Sidebar"]').should('have.attr', 'aria-expanded', 'false').click();
    cy.get('.feed-drawer-wrapper').should('be.visible');
    cy.get('.feed-drawer-wrapper button[title="Close"]').click();
    cy.get('.feed-drawer-wrapper').should('not.exist');
    cy.get('button[title="Toggle Sidebar"]').should('have.attr', 'aria-expanded', 'false');
    cy.get('.smart-activity-bar button[title="Multimedia Gallery"]').click();
    cy.get('button[title="Toggle Sidebar"]').click();
    cy.get('.feed-drawer-wrapper').should('be.visible');
    cy.get('.feed-drawer-wrapper button[title="Close"]').click();
    cy.get('.feed-drawer-wrapper').should('not.exist');
    cy.get('button[title="Toggle Sidebar"]')
      .should('have.attr', 'aria-expanded', 'false')
      .click();
    cy.get('.feed-drawer-wrapper').should('be.visible');
    cy.get('.compact-sidebar-wrapper > .fixed').click('topRight');
    cy.get('.feed-drawer-wrapper').should('not.exist');
    cy.get('button[title="Toggle Sidebar"]').click();
    cy.contains('.drawer-actions button', 'Settings').click();
    cy.get('[data-settings-modal="true"]').should('be.visible');
    cy.get('.settings-categories').should('be.visible');
  });
});
