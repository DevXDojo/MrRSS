describe('Settings special pages', () => {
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

  it('reflects edited and unlimited token budgets in the usage meter', () => {
    cy.intercept('GET', '/api/ai-usage', { usage: 120, limit: 0, limit_reached: false });
    cy.intercept('POST', '/api/settings', { success: true });
    cy.contains(modal + ' nav button', /^AI$/).click();
    const input = '[data-testid="ai-usage-limit-input"]';
    const status = '[data-testid="ai-usage-status"]';
    cy.get(input).clear().type('400');
    cy.get(status).find('[role="meter"]').should('have.attr', 'aria-valuenow', '30');
    cy.get(input).clear().type('100');
    cy.get(status).should('have.attr', 'data-status', 'error');
    cy.get(status).find('[role="meter"]').should('have.attr', 'aria-valuenow', '100');
    cy.get(input).clear().type('0');
    cy.get(status).should('contain.text', '∞').find('[role="meter"]').should('not.exist');
  });

  it('shows the last measurements during network detection and restores the action on failure', () => {
    cy.intercept('GET', '/api/network/info', {
      detection_success: true,
      bandwidth_mbps: 25.5,
      latency_ms: 13,
    });
    cy.intercept('POST', '/api/network/detect', { statusCode: 503, delay: 600 }).as('detect');
    cy.contains(modal + ' nav button', 'Network').click();
    const metrics = content + ' [data-setting-id="setting.network.reDetectNetwork"]';
    cy.get(metrics).should('contain.text', '25.5').and('contain.text', '13');
    cy.get(metrics).find('button').click();
    cy.get(metrics).should('have.attr', 'aria-busy', 'true');
    cy.get(metrics).should('contain.text', '25.5').find('button').should('be.disabled');
    cy.wait('@detect');
    cy.get(content).find('[role="alert"]').should('be.visible');
    cy.get(metrics).find('button').should('be.enabled');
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
      .find('.reading-trend-info')
      .should('contain.text', '2 active days')
      .and('contain.text', 'Daily high: 5');
    cy.get(content).find('.reading-day').should('have.length', 7);
    cy.get(content)
      .find('.reading-bar-value')
      .should(($labels) => {
        expect(Array.from($labels, (label) => label.textContent?.trim())).to.deep.equal([
          '2',
          '0',
          '5',
          '0',
          '0',
          '0',
          '0',
        ]);
      });
    cy.get(content)
      .find('.is-peak .reading-bar-value')
      .should('be.visible')
      .and('contain.text', '5');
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

  it('keeps daily highs separate from multi-day chart totals and clears an empty period', () => {
    cy.intercept('GET', '/api/statistics?period=week*', {
      start_date: '2026-01-05',
      end_date: '2026-01-11',
      totals: {},
    });
    cy.intercept('GET', '/api/statistics?period=year*', {
      start_date: '2026-01-01',
      end_date: '2026-12-31',
      totals: { article_read: 11 },
      daily_data: {
        '2026-01-01': { article_read: 5 },
        '2026-01-02': { article_read: 6 },
      },
    }).as('year');
    cy.contains(modal + ' nav button', 'Statistics').click();
    cy.get(content).find('[data-setting-id="statistic.year"]').click();
    cy.wait('@year');
    cy.get(content).find('.reading-trend-info').should('contain.text', 'Daily high: 6');
    cy.get(content).find('.reading-trend-scale').should('contain.text', '11');
    cy.get(content).find('[data-setting-id="statistic.week"]').click();
    cy.get(content).find('.reading-trend-empty').should('be.visible');
    cy.get(content).find('.reading-trend-chart').should('not.exist');
  });

  it('keeps the inverted Miniflux logo on the dark surface when browsing plugins', () => {
    cy.viewport(390, 740);
    cy.contains(modal + ' nav button', 'Plugins').click();
    cy.get(content)
      .find('img[alt="Miniflux"]')
      .should('be.visible')
      .and(($logo) => {
        expect($logo.attr('src')).to.include('miniflux-dark.svg');
        const surface = $logo.closest('.setting-group-children')[0];
        expect(getComputedStyle($logo[0]).backgroundColor).to.equal(
          getComputedStyle(surface).backgroundColor
        );
      });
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
