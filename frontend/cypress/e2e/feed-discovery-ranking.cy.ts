describe('Feed discovery ranking', () => {
  const source = { id: 1, title: '开源数据库与查询优化', url: 'https://source.example/rss' };
  const candidates = [
    {
      name: 'SQL Performance Notes',
      homepage: 'https://sql.example',
      rss_feed: 'https://sql.example/rss.xml',
      matched_feed: source.title,
      from_article: true,
    },
    {
      name: 'Plane and Train',
      homepage: 'https://travel.example',
      rss_feed: 'https://travel.example/rss.xml',
    },
  ];

  beforeEach(() => {
    cy.intercept('GET', '/api/settings', { body: { language: 'en-US' } });
    cy.intercept('GET', '/api/feeds', { body: [source] });
    cy.visit('/');
    cy.get('#app').children().should('have.length.greaterThan', 0);
  });

  it('displays ranked results and explains the stronger match and its origin', () => {
    cy.intercept('POST', '/api/feeds/discover/start', {
      statusCode: 202,
      body: { status: 'started' },
    });
    cy.intercept('GET', '/api/feeds/discover/progress', {
      body: { is_complete: true, feeds: candidates },
    });
    cy.window().then((win) =>
      win.dispatchEvent(new win.CustomEvent('show-discover-blogs', { detail: source }))
    );
    cy.contains('h2', 'Discover Feeds').should('be.visible');
    const dialog = '[role="dialog"].overlay-dialog';
    cy.get(dialog).find('button[aria-label="Close"]').should('have.length', 1);
    cy.get(dialog).find('button.overlay-primary').should('have.length', 1).and('be.disabled');
    cy.contains('h3', 'SQL Performance Notes')
      .should('be.visible')
      .closest('div')
      .should('contain.text', 'Similar topics to ' + source.title)
      .and('contain.text', 'Found in recent articles');
    cy.get('h3')
      .filter((_, title) => candidates.some(({ name }) => title.textContent === name))
      .first()
      .should('have.text', 'SQL Performance Notes');
    cy.contains(dialog + ' label', 'SQL Performance Notes').click();
    cy.get(dialog).find('input[type="checkbox"]').first().should('be.checked');
    cy.contains(dialog + ' button', 'Subscribe Selected (1)').should('be.enabled');
  });

  it('can rescan subscriptions after the normal batch has already completed', () => {
    cy.intercept('POST', '/api/feeds/discover-all/start', { body: { status: 'complete' } });
    cy.intercept('POST', /\/api\/feeds\/discover-all\/start\?rescan=true$/, {
      statusCode: 202,
      body: { status: 'started', total: 1 },
    }).as('rescan');
    cy.intercept('GET', '/api/feeds/discover-all/progress', {
      body: { is_complete: true, feeds: candidates },
    });
    cy.window().then((win) =>
      win.dispatchEvent(new win.CustomEvent('show-settings', { detail: { tab: 'feeds' } }))
    );
    cy.get('[data-setting-id="modal.discovery.startDiscovery"]').should('be.visible').click();
    cy.contains('button', 'Rescan all subscriptions').should('be.visible').click();
    cy.wait('@rescan');
    cy.contains('h3', 'SQL Performance Notes').should('be.visible');
  });
});
