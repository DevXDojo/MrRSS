describe('Theme color', () => {
  const preference = '(prefers-color-scheme: dark)';
  const colorSetting = '[data-setting-id="setting.general.themeColor"]';
  const themeSetting = '[data-setting-id="setting.general.theme"]';
  const activeTab = '[data-settings-modal] nav button[aria-current="page"]';

  function openGeneralSettings() {
    cy.get('button[title^="Settings"]').click();
    cy.contains('[data-settings-modal] nav button', 'General').click();
  }

  it('previews and saves a color independently of the appearance mode', () => {
    let saved: Record<string, string> = {
      language: 'en-US',
      theme: 'auto',
      refresh_mode: 'never',
      update_check_enabled: 'false',
    };
    cy.intercept('GET', '/api/settings', (request) => request.reply(saved));
    cy.intercept('POST', '/api/settings', (request) => {
      saved = { ...saved, ...request.body };
      request.reply(saved);
    }).as('saveSettings');

    let setSystemDark: (dark: boolean) => void;
    cy.visit('/', {
      onBeforeLoad(win) {
        let dark = false;
        const media = new win.EventTarget();
        Object.defineProperty(media, 'matches', { get: () => dark });
        const matchMedia = win.matchMedia.bind(win);
        cy.stub(win, 'matchMedia').callsFake((query: string) =>
          query === preference ? media : matchMedia(query)
        );
        setSystemDark = (value) => {
          dark = value;
          media.dispatchEvent(new win.Event('change'));
        };
      },
    });

    openGeneralSettings();
    // A preference must look editable even before hovering or opening it.
    cy.get(themeSetting)
      .find('button.select-trigger')
      .should(($trigger) => {
        const style = getComputedStyle($trigger[0]);
        expect(style.borderStyle).to.eq('solid');
        expect(parseFloat(style.borderWidth)).to.be.at.least(1);
        expect(style.borderColor).not.to.eq('rgba(0, 0, 0, 0)');
        expect(style.borderColor).not.to.eq(style.backgroundColor);
      })
      .find('.select-arrow')
      .should('be.visible');
    cy.get(colorSetting).find('input:checked').should('have.value', 'blue');
    cy.contains(colorSetting + ' label', 'Tech Blue').should('be.visible');
    cy.contains(colorSetting + ' label', 'Twilight Purple').click();
    cy.get('html').should('have.attr', 'data-theme-color', 'purple');
    cy.get('html').should('not.have.class', 'dark-mode');
    cy.get(activeTab).should('have.css', 'color', 'rgb(109, 40, 217)');
    cy.wait('@saveSettings').its('request.body').should('include', {
      theme: 'auto',
      theme_color: 'purple',
    });

    cy.then(() => setSystemDark(true));
    cy.get('html').should('have.class', 'dark-mode');
    cy.get(activeTab).should('have.css', 'color', 'rgb(196, 181, 253)');
    cy.get(colorSetting).find('input:checked').should('have.value', 'purple');

    cy.contains(colorSetting + ' label', 'Graphite Black').click();
    cy.get('html').should('have.class', 'dark-mode');
    cy.get(activeTab).should('have.css', 'color', 'rgb(209, 213, 219)');
    cy.wait('@saveSettings').its('request.body').should('include', {
      theme: 'auto',
      theme_color: 'graphite',
    });

    cy.get(themeSetting).find('button').click();
    cy.contains('.select-option', /^Light$/).click();
    cy.get('html').should('not.have.class', 'dark-mode');
    cy.wait('@saveSettings').its('request.body').should('include', {
      theme: 'light',
      theme_color: 'graphite',
    });

    cy.contains(colorSetting + ' label', 'Autumn Orange').click();
    cy.get(activeTab).should('have.css', 'color', 'rgb(154, 67, 18)');
    cy.wait('@saveSettings').its('request.body').should('include', {
      theme: 'light',
      theme_color: 'orange',
    });

    cy.reload();
    openGeneralSettings();
    cy.get(colorSetting).find('input:checked').should('have.value', 'orange');
    cy.get(activeTab).should('have.css', 'color', 'rgb(154, 67, 18)');
  });
});
