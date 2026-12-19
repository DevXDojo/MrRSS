describe('Settings search', () => {
  const modal = '[data-settings-modal="true"]';
  const content = modal + ' [data-settings-content]';

  function openSettings() {
    cy.window().then((win) => win.dispatchEvent(new win.CustomEvent('show-settings')));
    cy.get(modal).should('be.visible');
  }

  function openSearch() {
    cy.get(modal).find('nav button').first().should('have.text', 'Search').click();
  }

  beforeEach(() => {
    cy.intercept('GET', '/api/settings', {
      body: { language: 'en-US', theme: 'dark', proxy_enabled: 'false' },
    });
    cy.intercept('GET', '/api/settings/data-directory', { statusCode: 501 });
    cy.intercept('POST', '/api/settings', { body: { success: true } }).as('saveSettings');
    cy.visit('/');
    cy.get('#app').children().should('have.length.greaterThan', 0);
    openSettings();
  });

  it('moves search to the content panel and jumps to the selected control on a narrow screen', () => {
    cy.viewport(390, 740);
    cy.get(modal).find('.settings-categories').should('be.visible');
    cy.get(modal).find('.settings-header .settings-search').should('not.exist');
    cy.get(content).find('[role="combobox"]').should('be.visible');
    cy.contains(modal + ' nav button', 'General').click();
    cy.get(modal).find('.settings-header h3').should('contain.text', 'General');
    cy.get(modal).find('.settings-header button[aria-label="Back"]').click();
    cy.get(content).find('[role="combobox"]').should('be.visible').and('not.be.focused');
    cy.get(content).find('.search-suggestions').should('not.exist');
    cy.get(content).find('[role="combobox"]').click();
    cy.contains(content + ' button', 'Can I make the article text bigger?').click();
    cy.get(content).find('[role="option"]').first().should('contain.text', 'Content Font Size');
    cy.get(content).find('[role="option"] button').first().click();
    cy.get(modal).find('.settings-header h3').should('contain.text', 'Typography');
    cy.get(content)
      .find('[data-setting-id="setting.typography.contentFontSize"]')
      .should('have.attr', 'data-settings-search-match', 'true')
      .and('be.focused');
    cy.go('back');
    cy.get(content).find('[role="option"]').first().should('contain.text', 'Content Font Size');
    cy.get(content).find('.search-cancel').click();
    cy.get(content).find('.settings-categories').should('be.visible');
  });

  it('points to a hidden setting prerequisite without making one edit a frequent setting', () => {
    openSearch();
    cy.get(content).then(($panel) => {
      const panel = $panel[0].getBoundingClientRect();
      const field = $panel.find('[role="combobox"]')[0].getBoundingClientRect();
      const title = $panel.find('.search-heading h2')[0].getBoundingClientRect();
      const introduction = $panel.find('.settings-search-main')[0].getBoundingClientRect();
      expect(field.x).to.be.closeTo(title.x, 2);
      expect(introduction.y + introduction.height / 2).to.be.lessThan(panel.y + panel.height / 2);
    });
    cy.get(content).find('[role="combobox"]').type('porxy host{enter}');
    cy.get(content).find('[role="status"]').should('contain.text', 'start with “Enable Proxy”');
    cy.get(content)
      .find('[data-setting-id="setting.network.enableProxy"]')
      .should('have.attr', 'data-settings-search-match', 'true');
    cy.get(content).find('[data-setting-id="setting.network.proxyHost"]').should('not.exist');

    cy.get(content).find('[data-setting-id="setting.network.enableProxy"] input').check();
    cy.get(content).find('[data-setting-id="setting.network.proxyHost"]').should('be.visible');
    cy.wait('@saveSettings');

    cy.get(modal).find('button[aria-label="Close"]').first().click();
    openSettings();
    openSearch();
    cy.get(content).should('not.contain.text', 'Frequently used settings');
    cy.contains(content + ' button', 'Some feeds are unreachable').should('not.exist');
    cy.contains(content + ' button', 'Can I make the article text bigger?').should('be.visible');
  });

  it('opens the article font size from a query mixing Chinese and English', () => {
    openSearch();
    cy.get(content).find('[role="combobox"]').type('文章 font size');
    cy.get(content).find('[role="option"]').first().should('contain.text', 'Content Font Size');
    cy.get(content).find('[role="combobox"]').type('{enter}');
    cy.get(content)
      .find('[data-setting-id="setting.typography.contentFontSize"]')
      .should('have.attr', 'data-settings-search-match', 'true')
      .and('be.focused');
  });

  it('shows both subscription operations and jumps to the second with the keyboard', () => {
    openSearch();
    cy.get(content).find('[role="combobox"]').type('import and export subscriptions');
    cy.get(content).find('[role="option"]').should('have.length', 2);
    cy.get(content).find('[role="option"]').eq(0).should('contain.text', 'Import Feeds');
    cy.get(content).find('[role="option"]').eq(1).should('contain.text', 'Export Feeds');
    cy.get(content).find('[role="combobox"]').type('{downarrow}{downarrow}{enter}');
    cy.get(content)
      .find('[data-setting-id="modal.opml.export"]')
      .should('have.attr', 'data-settings-search-match', 'true')
      .and('be.focused');
  });

  it('returns to the same query and result with Ctrl+F and clears it with Escape', () => {
    cy.get(content)
      .find('[role="combobox"]')
      .should('be.focused')
      .type('import and export subscriptions');
    cy.get(content).find('[role="combobox"]').type('{downarrow}{downarrow}{enter}');
    cy.get(content)
      .find('[data-setting-id="modal.opml.export"]')
      .should('be.focused')
      .trigger('keydown', { key: 'f', ctrlKey: true });
    cy.get(content)
      .find('[role="combobox"]')
      .should('be.focused')
      .and('have.value', 'import and export subscriptions');
    cy.get(content)
      .find('[role="option"][aria-selected="true"]')
      .should('contain.text', 'Export Feeds');
    cy.get(content).find('[role="combobox"]').type('{esc}').should('have.value', '');
    cy.get(modal).should('be.visible');
    cy.get(content).find('[role="combobox"]').type('{esc}');
    cy.get(modal).should('not.exist');
  });

  it('finds a configured key combination and jumps to its shortcut row', () => {
    cy.intercept('GET', '/api/settings', {
      body: { language: 'en-US', shortcuts: '{"refreshFeeds":"Ctrl+Alt+k"}' },
    }).as('configuredShortcuts');
    cy.get(modal).find('button[aria-label="Close"]').first().click();
    openSettings();
    cy.wait('@configuredShortcuts');
    cy.get(content).find('[role="combobox"]').type('Alt+Ctrl+K');
    cy.get(content)
      .find('[role="option"]')
      .should('have.length', 1)
      .find('kbd')
      .should('have.text', 'Ctrl+Alt+k');
    cy.get(content).find('[role="combobox"]').type('{enter}');
    cy.get(content).find('[data-setting-id="shortcut.refreshFeeds"]').should('be.focused');
  });

  it('continues keyboard navigation at the first newly shown result', () => {
    cy.get(content).find('[role="combobox"]').type('AI');
    cy.get(content).find('[role="option"]').should('have.length', 20);
    cy.contains(content + ' button', 'Show more results').click();
    cy.get(content).find('[role="combobox"]').should('be.focused');
    cy.get(content).find('[role="option"]').eq(20).should('have.attr', 'aria-selected', 'true');
  });

  it('suggests daily scenarios and direct shortcuts after recurring use', () => {
    cy.window().then((win) => {
      const lastVisitAt = Date.now() - 60 * 60 * 1000;
      const usage = { count: 5, visits: 3, lastUsed: lastVisitAt, lastVisitAt };
      win.localStorage.setItem(
        'mrrss.settingsUsage.v1',
        JSON.stringify({
          'general:setting.database.mediaCacheEnabled': usage,
          'general:setting.general.language': usage,
        })
      );
    });
    cy.get(modal).find('button[aria-label="Close"]').first().click();
    openSettings();
    cy.contains(
      content + ' button',
      'Can I see article pictures on the train with no signal?'
    ).should('be.visible');
    cy.contains(content + ' button', 'How do I subscribe to a new website?').should('be.visible');
    cy.get(content).should('contain.text', 'Frequently used settings');
    cy.contains(content + ' button', 'Language').click();
    cy.get(content)
      .find('[data-setting-id="setting.general.language"]')
      .should('have.attr', 'data-settings-search-match', 'true');
    cy.get(content).find('[role="option"]').should('not.exist');
  });

  it('opens a control found by the local model from a conversational query', () => {
    const match = 'general:setting.general.closeToTray';
    const query = '点窗口右上角的叉之后别退出，能留在系统里吗';
    cy.intercept('POST', '/api/settings/search/similarity', (request) => {
      expect(request.body.query).to.equal(query);
      expect(request.body.candidates.map((candidate: { id: string }) => candidate.id)).to.include(
        match
      );
      request.reply({ body: { match } });
    }).as('settingSimilarity');

    openSearch();
    cy.get(content).find('[role="combobox"]').type(query, { delay: 0 });
    cy.wait('@settingSimilarity');
    cy.get(content).find('[role="option"]').should('have.length', 1).click();
    cy.get(content)
      .find('[data-setting-id="setting.general.closeToTray"]')
      .should('have.attr', 'data-settings-search-match', 'true');
  });

  it('shows translation, proxy and AI settings for a translation error with AI enabled', () => {
    cy.intercept('GET', '/api/settings', {
      body: {
        language: 'en-US',
        translation_enabled: 'true',
        translation_provider: 'ai',
        proxy_enabled: 'true',
      },
    }).as('aiTranslationSettings');
    cy.get(modal).find('button[aria-label="Close"]').first().click();
    openSettings();
    cy.wait('@aiTranslationSettings');
    openSearch();
    cy.contains(content + ' button', 'Translation failed. How do I fix it?').click();
    cy.get(content).find('[role="option"]').should('have.length', 5);
    cy.get(content).find('[role="option"]').eq(1).should('contain.text', 'Proxy Host');
    cy.get(content).find('[role="option"]').eq(4).should('contain.text', 'Test All');
    cy.get(content).find('[role="option"]').eq(2).click();
    cy.get(content)
      .find('[data-setting-id="translationProfile"]')
      .should('have.attr', 'data-settings-search-match', 'true');
  });

  it('shows the four default Chinese questions and routes them to the related settings', () => {
    cy.intercept('GET', '/api/settings', {
      body: { language: 'zh-CN', translation_enabled: 'false' },
    }).as('chineseSettings');
    cy.get(modal).find('button[aria-label="Close"]').first().click();
    openSettings();
    cy.wait('@chineseSettings');

    const prompts = [
      ['怎么订阅一个新的网站？', '添加订阅'],
      ['翻译失败了，怎么解决？', '启用翻译'],
      ['在哪里配置 AI？', '添加配置'],
      ['能把正文的字放大吗？', '正文字号'],
    ];
    cy.get(content)
      .find('.search-suggestions button')
      .should(($buttons) => {
        expect($buttons.toArray().map((button) => button.textContent.trim())).to.deep.equal(
          prompts.map(([question]) => question)
        );
      });

    for (const [question, result] of prompts) {
      cy.contains(content + ' button', question).click();
      cy.get(content).find('[role="option"]').first().should('contain.text', result);
      cy.get(content).find('[role="combobox"]').clear();
    }
  });
});
