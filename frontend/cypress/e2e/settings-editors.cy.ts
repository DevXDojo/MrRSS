describe('Settings editor dialogs', () => {
  const modal = '[data-settings-modal="true"]';
  const editor = '[data-settings-editor]';

  const profile = {
    id: 10,
    name: 'Local Reader',
    endpoint: 'https://example.test/v1/chat/completions',
    model: 'reader-model',
    api_key: '****1234',
    custom_headers: '',
    is_default: false,
  };

  beforeEach(() => {
    cy.intercept('GET', '/api/settings', {
      body: {
        language: 'en-US',
        theme: 'light',
        refresh_mode: 'fixed',
        update_interval: '30',
        rules: JSON.stringify([
          {
            id: 1,
            name: 'First rule',
            enabled: true,
            position: 0,
            conditions: [],
            actions: ['favorite'],
          },
          {
            id: 2,
            name: 'Second rule',
            enabled: false,
            position: 1,
            conditions: [],
            actions: ['favorite'],
          },
        ]),
      },
    });
    cy.intercept('GET', '/api/ai/profiles', { body: [profile] });
    cy.intercept('GET', '/api/ai/profiles/10', { body: profile });
    cy.intercept('GET', '/api/feeds', {
      body: [{ id: 30, title: 'Design Weekly', url: 'https://example.test/feed.xml' }],
    });
    cy.intercept('GET', '/api/settings/data-directory', { statusCode: 501 });
    cy.visit('/');
    cy.get('#app').children().should('have.length.greaterThan', 0);
    cy.window().then((win) => win.dispatchEvent(new win.CustomEvent('show-settings')));
    cy.get(modal).should('be.visible');
  });

  it('opens new profile and rule forms as dialogs over settings', () => {
    cy.intercept('POST', '/api/ai/profiles/test-config', { statusCode: 400 }).as('testConfig');
    cy.contains(`${modal} nav button`, /^AI$/).click();
    cy.contains(`${modal} button`, 'Add Profile').click();
    cy.get(`${editor} [role="dialog"]`).should('be.visible').and('contain.text', 'Add Profile');
    cy.get(`${modal} .settings-window`).should('have.attr', 'inert');
    cy.contains(`${editor} [role="tab"]`, 'Custom Headers').click();
    cy.contains(`${editor} button`, /^Save$/).click();
    cy.get(`${editor} input[aria-invalid="true"]`).should('be.focused');
    cy.contains(`${editor} small`, 'Profile name is required').should('be.visible');
    cy.get(`${editor} input[id$="-model"]`).then(($model) => {
      const original = String($model.val());
      cy.wrap($model).clear();
      cy.get(`${editor} [data-testid="test-connection"]`).click();
      cy.wrap($model).should('be.focused').and('have.attr', 'aria-invalid', 'true');
      cy.contains(`${editor} small`, 'Model name is required').should('be.visible');
      cy.get('@testConfig.all').should('have.length', 0);
      cy.wrap($model).type(original);
    });
    cy.get(`${editor} [aria-label="Close"]`).click();
    cy.contains(`${modal} button`, 'Add Profile').should('be.focused');

    cy.contains(`${modal} nav button`, 'Rules').click();
    cy.contains(`${modal} button`, 'Add Rule').click();
    cy.get(`${editor} [role="dialog"]`).should('be.visible').and('contain.text', 'Add Rule');
    cy.contains(`${editor} button`, 'Cancel').click();
    cy.get(editor).should('not.exist');
    cy.contains(`${modal} button`, 'Add Rule').should('be.focused');
  });

  it('tests the latest request headers and keeps a dirty dialog open when discard is declined', () => {
    cy.viewport(390, 740);
    cy.intercept('POST', '/api/ai/profiles/test-config', {
      body: { config_valid: true, connection_success: true, response_time_ms: 8 },
    }).as('testConfig');
    cy.contains(`${modal} nav button`, /^AI$/).click();
    cy.get(`${modal} [aria-label="Edit Profile"]`).click();
    cy.get(`${editor} [role="dialog"]`).should('be.focused').and('have.css', 'outline-style', 'none');
    cy.contains(`${editor} [role="tab"]`, 'Custom Headers').click();
    cy.contains(`${editor} button`, 'Add Header').click();
    cy.get(`${editor} .key-value-pair input`).eq(0).type('X-Client');
    cy.get(`${editor} .key-value-pair input`).eq(1).type('MrRSS');
    cy.contains(`${editor} button`, 'Test Configuration').click();
    cy.wait('@testConfig').its('request.body').should('include', {
      profile_id: 10,
      custom_headers: '{"X-Client":"MrRSS"}',
    });

    cy.get(`${editor} [aria-label="Close"]`).click();
    cy.contains('h3', 'Unsaved Changes').closest('[role="dialog"]').should('be.focused');
    cy.press(Cypress.Keyboard.Keys.TAB);
    cy.contains('h3', 'Unsaved Changes')
      .closest('[role="dialog"]')
      .contains('button', 'Cancel')
      .should('be.focused')
      .click();
    cy.contains('h3', 'Unsaved Changes').should('not.exist');
    cy.get(`${editor} .key-value-pair input`).eq(1).should('have.value', 'MrRSS');
    cy.get(`${editor} [data-modal-open]`).should('have.attr', 'data-modal-open', 'true');
    cy.get('body').type('{esc}');
    cy.contains('h3', 'Unsaved Changes').closest('[data-modal-open]').contains('button', 'Discard').click();
    cy.get(editor).should('not.exist');
    cy.get(`${modal} [aria-label="Edit Profile"]`).should('be.focused');
  });

  it('locates an incomplete rule condition before saving the rule', () => {
    cy.intercept('POST', '/api/settings', { body: { success: true } }).as('saveRule');
    cy.contains(`${modal} nav button`, 'Rules').click();
    cy.get(`${modal} [aria-label="Edit Rule"]`).first().click();
    cy.contains(`${editor} button`, 'Add Condition').click();
    const value = `${editor} [data-condition-value] input`;
    cy.get(value).should('be.focused');
    cy.contains(`${editor} [role="tab"]`, 'Actions').click();
    cy.contains(`${editor} button`, 'Save Changes').click();
    cy.get(value).should('be.focused').and('have.attr', 'aria-invalid', 'true');
    cy.contains(`${editor} [role="alert"]`, 'Enter a value for this condition').should('be.visible');
    cy.get('@saveRule.all').should('have.length', 0);
    cy.get(value).type('Design Weekly');
    cy.contains(`${editor} button`, 'Save Changes').click();
    cy.wait('@saveRule').then(({ request }) => {
      expect(JSON.parse(request.body.rules)[0].conditions[0].value).to.equal('Design Weekly');
    });
    cy.get(editor).should('not.exist');
  });

  it('keeps a failed rule edit open and preserves the rule order and enable state on retry', () => {
    let attempts = 0;
    cy.intercept('POST', '/api/settings', (request) => {
      attempts++;
      request.reply(attempts === 1 ? { statusCode: 500 } : { body: { success: true } });
    }).as('saveRule');
    cy.contains(`${modal} nav button`, 'Rules').click();
    cy.get(`${modal} [aria-label="Edit Rule"]`).last().click();
    cy.get(`${editor} input[type="text"]`).first().clear().type('Updated rule');
    cy.contains(`${editor} button`, 'Save Changes').click();
    cy.wait('@saveRule');
    cy.get(`${editor} [role="alert"]`).should('be.visible');
    cy.get(`${editor} input[type="text"]`).first().should('have.value', 'Updated rule');
    cy.contains(`${editor} button`, 'Save Changes').click();
    cy.wait('@saveRule').then(({ request }) => {
      expect(JSON.parse(request.body.rules)[1]).to.include({
        id: 2,
        name: 'Updated rule',
        enabled: false,
        position: 1,
      });
    });
    cy.get(editor).should('not.exist');
    cy.get(`${modal} [aria-label="Edit Rule"]`).last().should('be.focused');
  });

  it('automatically saves a dependent setting and shows the saved value after reopening', () => {
    const settings = {
      language: 'en-US',
      theme: 'light',
      refresh_mode: 'fixed',
      update_interval: '30',
    };
    cy.intercept('GET', '/api/settings', (request) => request.reply({ body: settings }));
    cy.intercept('POST', '/api/settings', (request) => {
      Object.assign(settings, request.body);
      request.reply({ body: { success: true } });
    }).as('autoSave');
    cy.contains(`${modal} nav button`, 'General').click();
    const interval = `${modal} [data-setting-id="setting.update.autoUpdateInterval"] input`;
    cy.get(interval).invoke('val', '45').trigger('input').trigger('change');
    cy.wait('@autoSave').its('request.body.update_interval').should('equal', '45');
    cy.get(`${modal} .settings-header [aria-label="Close"]`).click();
    cy.get(modal).should('not.exist');
    cy.window().then((win) =>
      win.dispatchEvent(new win.CustomEvent('show-settings', { detail: { tab: 'general' } }))
    );
    cy.get(interval).should('have.value', '45');
  });

  it('keeps bulk actions reachable on a narrow screen when a feed is selected', () => {
    cy.viewport(390, 740);
    cy.contains(`${modal} nav button`, /^Feeds$/).click();
    cy.get(`${modal} [data-testid="feed-list-grid"]`).should('contain.text', 'Design Weekly');
    cy.get(`${modal} .feed-management-toolbar`).should(($toolbar) => {
      const field = $toolbar.find('[data-testid="feed-sort-select"]')[0].getBoundingClientRect();
      const direction = $toolbar
        .find('[data-testid="feed-sort-direction"]')[0]
        .getBoundingClientRect();
      expect(direction.top + direction.height / 2).to.be.closeTo(field.top + field.height / 2, 1);
      expect(direction.left).to.be.at.least(field.right);
    });
    cy.get(`${modal} [data-testid="feed-select-all"]`).check();
    cy.get(
      `${modal} .feed-management-toolbar-selected [data-setting-id="common.action.deleteSelected"]`
    )
      .should('be.visible')
      .and('be.enabled');
    cy.get(`${modal} [data-testid="feed-select-all"]`).uncheck();
    cy.get(`${modal} .feed-management-toolbar-selected`).should('not.exist');
  });
});
