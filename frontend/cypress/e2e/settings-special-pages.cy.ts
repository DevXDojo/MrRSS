describe('Settings statistics and about', () => {
  const modal = '[data-settings-modal="true"]';
  const content = modal + ' [data-settings-content]';

  beforeEach(() => {
    cy.intercept('GET', '/api/settings', {
      body: { language: 'en-US', theme: 'dark', update_check_enabled: 'false' },
    });
    cy.intercept('GET', '/api/version', { body: { version: '2.0.0' } });
    cy.visit('/');
    cy.get('#app').children().should('have.length.greaterThan', 0);
    cy.window().then((win) => win.dispatchEvent(new win.CustomEvent('show-settings')));
    cy.get(modal).should('be.visible');
  });

  it('uses reading counts for the trend and keeps lifetime totals without a date chart', () => {
    cy.intercept(
      { method: 'GET', pathname: '/api/statistics', query: { period: 'week' } },
      {
        body: {
          period: 'week',
          start_date: '2026-11-23',
          end_date: '2026-11-29',
          totals: { article_read: 7 },
          daily_data: {
            '2026-11-23': { article_read: 2 },
            '2026-11-24': { article_view: 9 },
            '2026-11-25': { article_read: 5 },
          },
        },
      }
    ).as('week');
    cy.intercept(
      { method: 'GET', pathname: '/api/statistics', query: { period: 'all' } },
      {
        body: { period: 'all', start_date: '', end_date: '', totals: { article_read: 12 } },
      }
    ).as('allTime');

    cy.contains(modal + ' nav button', 'Statistics').click();
    cy.wait('@week');
    cy.get(content).should('have.css', 'background-image', 'none');
    cy.get(content).find('.reading-trend-bars li').should('have.length', 7);
    cy.get(content)
      .find('.reading-trend-bar')
      .then(($bars) => {
        expect($bars[0].getBoundingClientRect().height).to.be.greaterThan(0);
        expect($bars[0].getBoundingClientRect().height).to.be.lessThan(
          $bars[2].getBoundingClientRect().height
        );
        expect($bars[1].getBoundingClientRect().height).to.equal(0);
      });
    cy.get(content).find('[data-setting-id="statistic.article_read"] dd').should('have.text', '7');

    cy.get(content).find('[data-setting-id="setting.statistic.allTime"]').click();
    cy.wait('@allTime');
    cy.get(content).find('.reading-trend').should('not.exist');
    cy.get(content).find('[data-setting-id="statistic.article_read"] dd').should('have.text', '12');
  });

  it('checks for an update from the brand area and shows the release action there', () => {
    cy.intercept('GET', '/api/check-updates', {
      body: { has_update: true, current_version: '2.0.0', latest_version: '2.0.1' },
    }).as('checkUpdates');
    cy.contains(modal + ' nav button', 'About').click();
    cy.get(content)
      .find('.about-identity')
      .within(() => {
        cy.contains('h2', 'MrRSS').should('be.visible');
        cy.contains('Version 2.0.0').should('be.visible');
        cy.contains('button', 'Check for Updates').click();
        cy.wait('@checkUpdates');
        cy.contains('Update available · 2.0.1').should('be.visible');
        cy.contains('button', 'Open the release page').should('be.visible');
      });
  });

  it('opens issue feedback and sponsorship in the browser', () => {
    cy.viewport(390, 740);
    cy.intercept('POST', '/api/browser/open', { body: { success: true } }).as('openBrowser');
    cy.contains(modal + ' nav button', 'About').click();
    cy.contains(content, 'Read smarter with AI.').should('be.visible');
    cy.contains(content + ' a', 'Report an issue')
      .should('have.attr', 'href', 'https://github.com/DevXDojo/MrRSS/issues')
      .click();
    cy.wait('@openBrowser')
      .its('request.body.url')
      .should('equal', 'https://github.com/DevXDojo/MrRSS/issues');

    cy.contains(content + ' a', 'Sponsor this project').should(
      'have.attr',
      'href',
      'https://ko-fi.com/ch3nyang'
    );
    cy.contains(content + ' a', 'Sponsor this project')
      .find('img')
      .should(($icon) => expect($icon[0].naturalWidth).to.be.greaterThan(0));
    cy.contains(content + ' a', 'Sponsor this project').click();
    cy.wait('@openBrowser').its('request.body.url').should('equal', 'https://ko-fi.com/ch3nyang');
  });
});
