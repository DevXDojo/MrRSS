describe('Local article discovery', () => {
  const feed = {
    id: 1,
    title: 'Developer Notes',
    category: '技术/编程',
    url: 'https://example.test/rss',
    image_url: '/assets/plugin_icons/rsshub.svg',
  };
  const article = {
    id: 101,
    feed_id: feed.id,
    feed_title: feed.title,
    url: 'https://example.test/browser',
    title: 'Diagnosing main-thread bottlenecks',
    published_at: '2026-01-04T00:00:00Z',
    is_read: true,
    excerpt: 'A result excerpt returned by the search API',
  };
  const newer = {
    ...article,
    id: 102,
    title: 'Profiling browser memory',
    published_at: '2026-01-05T00:00:00Z',
  };
  const related = {
    ...article,
    id: 103,
    title: '定位网页滑动掉帧的原因',
    published_at: '2026-01-06T00:00:00Z',
  };

  beforeEach(() => {
    cy.intercept('GET', '/api/settings', {
      body: {
        language: 'en-US',
        default_view_mode: 'rendered',
        translation_enabled: 'false',
        related_articles_enabled: 'true',
      },
    });
    cy.intercept('GET', '/api/feeds', { body: [feed] });
    cy.intercept('GET', /\/api\/articles\/content\?/, {
      body: { content: '<p>A short article about diagnosing page responsiveness.</p>' },
    });
    cy.visit('/');
    cy.get('[data-search-input]').should('be.visible');
  });

  it('keeps local search relevance order and opens a related article outside the result list', () => {
    cy.intercept('GET', /\/api\/articles\/search\?/, {
      body: [article, newer],
    }).as('localSearch');
    cy.intercept('GET', /\/api\/articles\/related\?id=101$/, {
      body: [related],
    });
    cy.intercept('GET', /\/api\/articles\/related\?id=103$/, {
      body: [],
    });
    cy.intercept('POST', '/api/ai/search', () => {
      throw new Error('Local search must not send a query to a configured provider');
    });
    cy.get('[data-search-input]').parent().within(() => {
      cy.get('span[aria-hidden="true"] svg').should('be.visible');
      cy.get('button').should('not.exist');
    });
    cy.get('[data-search-input]').type('浏览器卡顿');
    cy.wait('@localSearch').its('request.query.q').should('eq', '浏览器卡顿');
    cy.contains('[role="status"]', 'Local search results').should('be.visible');
    cy.contains('.article-list-scroll', article.excerpt).should('not.exist');
    cy.get('.article-list-scroll [data-article-id]')
      .first()
      .should('have.attr', 'data-article-id', String(article.id))
      .click();
    cy.contains('main button', feed.title).find('img').should('have.attr', 'src', feed.image_url);
    cy.contains('button', related.title)
      .should('be.visible')
      .find('img')
      .should('have.attr', 'src', feed.image_url);
    cy.contains('button', related.title).click();
    cy.contains('h1', related.title).should('be.visible');
  });

  it('clears local results when the query is erased', () => {
    cy.intercept('GET', /\/api\/articles\/search\?/, { body: [] }).as('localSearch');
    cy.get('[data-search-input]').type('no matches');
    cy.wait('@localSearch');
    cy.contains('.article-list-scroll', 'No articles found matching your search').should('be.visible');
    cy.get('[data-search-input]').clear();
    cy.contains('[role="status"]', 'Local search results').should('not.exist');
    cy.contains('.article-list-scroll', 'No articles found matching your search').should('not.exist');
    cy.get('@localSearch.all').should('have.length', 1);
  });

  it('shows the existing category as a suggestion and submits it only after acceptance', () => {
    cy.intercept('POST', '/api/feeds/suggest-category', { body: { category: feed.category } }).as(
      'suggestCategory'
    );
    cy.intercept('POST', '/api/feeds/add', { body: { feed_id: 2 } }).as('addFeed');
    cy.window().then((win) => win.dispatchEvent(new win.CustomEvent('show-add-feed')));
    cy.get('input[placeholder*="rsshub"]').type('https://example.test/new.xml');
    cy.wait('@suggestCategory')
      .its('request.body.url')
      .should('eq', 'https://example.test/new.xml');
    cy.get('[data-testid="suggested-feed-category"]').should('contain.text', feed.category).click();
    cy.get('[data-testid="suggested-feed-category"]').should('not.exist');
    cy.contains('button', 'Add Subscription').click();
    cy.wait('@addFeed').its('request.body.category').should('eq', feed.category);
  });

  it('returns from a failed subscription preview to the filled address', () => {
    cy.intercept('POST', '/api/feeds/preview', { statusCode: 503 }).as('preview');
    cy.window().then((win) => win.dispatchEvent(new win.CustomEvent('show-add-feed')));
    const url = 'https://example.test/research.xml';
    const address = 'input[placeholder*="rsshub"]';
    cy.get(address).click().type(url);
    cy.contains('button', 'Preview feed').click();
    cy.wait('@preview').its('request.body.url').should('equal', url);
    cy.contains('[role="alert"]', 'Could not load this feed').should('be.visible');
    cy.get('body').type('{esc}');
    cy.get(address).should('have.value', url);
    cy.contains('button', 'Preview feed').should('be.focused');
  });
});
