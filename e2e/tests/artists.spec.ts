import { expect } from '@playwright/test';
import { test } from '../fixtures/auth.fixture';

/**
 * Monitored Artists (DJI-428).
 *
 * Adding an artist resolves it against MusicBrainz (network, third-party
 * availability), so the create path is asserted where it is deterministic —
 * request validation and the form's wiring — rather than by driving a live
 * lookup. Everything else here is local to the app.
 */
test.describe('Artists Feature (DJI-428)', () => {
  const createdArtistIDs: string[] = [];

  async function getCsrfToken(page: any): Promise<string> {
    const cookies = await page.context().cookies();
    return cookies.find((c: any) => c.name === 'csrf_')?.value || '';
  }

  async function createArtistViaAPI(page: any, name: string): Promise<string> {
    const response = await page.request.post('/api/artists', {
      data: { name },
      headers: { 'X-CSRF-Token': await getCsrfToken(page) }
    });
    expect(response.status(), 'the e2e MusicBrainz stand-in must resolve the test artist').toBe(201);
    const artist = await response.json();
    createdArtistIDs.push(artist.ID);
    return artist.ID;
  }

  test.afterEach(async ({ authenticatedPage: page }) => {
    const csrfToken = await getCsrfToken(page);
    while (createdArtistIDs.length) {
      const id = createdArtistIDs.pop()!;
      const response = await page.request.delete(`/api/artists/${id}`, {
        headers: { 'X-CSRF-Token': csrfToken }
      });
      expect([200, 404]).toContain(response.status());
    }
  });

  async function listArtists(page: any) {
    return page.request.get('/api/artists');
  }

  // The e2e database is dropped and recreated per run (e2e/setup-test-db.sh).
  // Mutation journeys still clean up any rows they create so they also work in a
  // local stack whose database is reused between runs.
  test('1. Page loads - /artists shows the page header and the HTMX region', async ({ authenticatedPage: page }) => {
    await page.goto('/artists');

    await expect(page.locator('.page-heading')).toBeVisible();
    await expect(page.locator('.page-heading')).toHaveText('Monitored Artists');
    await expect(page.locator('#artists-region')).toBeVisible();
  });

  test('2. Partial loads - HTMX fills the region from /partials/artists', async ({ authenticatedPage: page }) => {
    const partialResponse = page.waitForResponse(resp => resp.url().includes('/partials/artists') && resp.status() === 200);
    await page.goto('/artists');
    await partialResponse;

    await expect(page.locator('.artists-region')).toBeVisible();
  });

  test('3. Empty state - a fresh install says nothing is monitored', async ({ authenticatedPage: page }) => {
    await page.goto('/artists');
    await page.waitForTimeout(500);

    await expect(page.locator('.empty-state')).toHaveText('No artists being monitored');
  });

  test('4. Add Artist opens the modal with the name and profile fields', async ({ authenticatedPage: page }) => {
    await page.goto('/artists');
    await page.waitForTimeout(500);

    await page.locator('button:has-text("Add Artist")').click();
    await page.waitForTimeout(500);

    await expect(page.locator('#modal-container')).toBeVisible();
    await expect(page.locator('#modal-container #name')).toBeVisible();
    await expect(page.locator('#modal-container #quality_profile_id')).toBeVisible();
    await expect(page.locator('#modal-container h3')).toHaveText('Add Artist');
  });

  test('5. The add form searches for the artist instead of creating one, and requires a name', async ({ authenticatedPage: page }) => {
    await page.goto('/artists');
    await page.waitForTimeout(500);

    await page.locator('button:has-text("Add Artist")').click();
    await page.waitForTimeout(500);

    // DJI-548 moved this form off /api/artists on purpose. Posting a bare name
    // auto-accepted MusicBrainz's top hit behind a comment claiming a
    // confidence check, so typing "Death" monitored "Napalm Death". The modal
    // now searches and creates only once a candidate is picked, so the
    // endpoint is asserted here to keep it pinned: pointing this back at
    // /api/artists to satisfy an old test would reinstate that defect.
    const form = page.locator('#modal-container form[hx-post="/api/artists/search"]');
    await expect(form).toBeVisible();
    // A name is the only input the search accepts; an empty submit must not reach it.
    await expect(form.locator('#name')).toHaveAttribute('required', '');
    // And the button reads Search, not Save or Add: this modal creates nothing yet.
    await expect(form.locator('button[type="submit"]')).toHaveText('Search');
  });

  test('6. Cancel closes the modal without creating anything', async ({ authenticatedPage: page }) => {
    await page.goto('/artists');
    await page.waitForTimeout(500);

    await page.locator('button:has-text("Add Artist")').click();
    await page.waitForTimeout(500);
    await expect(page.locator('#modal-container')).toBeVisible();

    await page.locator('#modal-container button:has-text("Cancel")').click();
    await page.waitForTimeout(500);

    await expect(page.locator('#modal-container')).not.toBeVisible();
    const response = await listArtists(page);
    expect(await response.json()).toEqual([]);
  });

  test('7. List API returns an array for the authenticated user', async ({ authenticatedPage: page }) => {
    const response = await listArtists(page);

    expect(response.status()).toBe(200);
    const body = await response.json();
    expect(Array.isArray(body)).toBe(true);
    expect(body).toHaveLength(0);
  });

  test('8. Add rejects a missing name with 400 - no lookup is attempted', async ({ authenticatedPage: page }) => {
    const csrfToken = await getCsrfToken(page);
    const response = await page.request.post('/api/artists', {
      data: { name: '' },
      headers: { 'X-CSRF-Token': csrfToken }
    });

    expect(response.status()).toBe(400);
    expect((await response.json()).error).toBe('name is required');
  });

  test('9. Sync reports 404 for an artist that is not monitored', async ({ authenticatedPage: page }) => {
    const csrfToken = await getCsrfToken(page);
    const response = await page.request.post('/api/artists/11111111-2222-4333-8444-555555555555/sync', {
      data: {},
      headers: { 'X-CSRF-Token': csrfToken }
    });

    expect(response.status()).toBe(404);
    expect((await response.json()).error).toBe('artist not found');
  });

  test('10. Navigation - the nav link reaches /artists from the dashboard', async ({ authenticatedPage: page }) => {
    await page.goto('/');
    await expect(page.locator('.dashboard')).toBeVisible();

    await page.locator('nav#primary-nav a:has-text("Artists")').click();
    await page.waitForTimeout(1000);

    await expect(page).toHaveURL(/\/artists$/);
    await expect(page.locator('.page-heading')).toHaveText('Monitored Artists');
  });

  test('11. Authorization - an unauthenticated request is refused', async ({ browser }) => {
    const context = await browser.newContext();
    const page = await context.newPage();

    const response = await page.request.get('/api/artists');

    expect(response.status()).toBe(401);
    await context.close();
  });

  test('12. Re-point mutates the artist and Remove replaces the page region', async ({ authenticatedPage: page }) => {
    const id = await createArtistViaAPI(page, 'Death');
    await page.goto('/artists');
    const card = page.locator(`#artist-${id}`);
    await expect(card).toBeVisible();

    await card.locator('button[aria-label^="Re-point"]').click();
    const form = page.locator('#modal-container form[hx-post="/api/artists/search"]');
    await expect(form).toBeVisible();
    await expect(form.locator('input[name="repoint_for"]')).toHaveValue(id);

    const oldMbidLabel = (await card.locator('.details span').first().textContent()) ?? '';
    const oldMbid = oldMbidLabel.replace(/^MBID:\s*/, '').trim();
    expect(oldMbid).not.toBe('');

    const searchResponsePromise = page.waitForResponse(response =>
      response.request().method() === 'POST' && response.url().endsWith('/api/artists/search')
    );
    await form.locator('input[name="name"]').fill('Napalm Death');
    await form.locator('button[type="submit"]').click();
    const searchResponse = await searchResponsePromise;
    expect(searchResponse.status()).toBe(200);

    const candidateRow = page.locator('#modal-container [role="listitem"]').filter({
      has: page.locator('.candidate-row .name', { hasText: /^Napalm Death$/ })
    });
    await expect(candidateRow).toHaveCount(1);
    const newMbid = await candidateRow.locator('input[name="musicbrainz_id"]').inputValue();
    expect(newMbid).not.toBe(oldMbid);

    const repointResponsePromise = page.waitForResponse(response =>
      response.request().method() === 'PATCH' && response.url().endsWith(`/api/artists/${id}/repoint`)
    );
    await candidateRow.locator('.candidate-row').click();
    const repointResponse = await repointResponsePromise;
    expect(repointResponse.status()).toBe(200);
    const repointMarkup = await repointResponse.text();
    const repointShape = await page.evaluate(({ markup, artistID }) => {
      const doc = new DOMParser().parseFromString(markup, 'text/html');
      const root = doc.body.firstElementChild;
      const artistCard = doc.getElementById(`artist-${artistID}`);
      return {
        rootIsArtistsRegion: root?.classList.contains('artists-region') ?? false,
        artistsRegionCount: doc.querySelectorAll('.artists-region').length,
        name: artistCard?.querySelector('.name')?.textContent?.trim() ?? '',
        mbid: artistCard?.querySelector('.details span')?.textContent?.trim() ?? ''
      };
    }, { markup: repointMarkup, artistID: id });
    expect(repointShape).toEqual({
      rootIsArtistsRegion: true,
      artistsRegionCount: 1,
      name: 'Napalm Death',
      mbid: `MBID: ${newMbid}`
    });

    const updatedCard = page.locator(`#artist-${id}`);
    await expect(page.locator('#modal-container')).not.toBeVisible();
    await expect(updatedCard.locator('.name')).toHaveText('Napalm Death');
    await expect(updatedCard.locator('.details span').first()).toHaveText(`MBID: ${newMbid}`);
    await expect(updatedCard.locator('.details')).not.toContainText(oldMbid);

    const remove = card.locator('button[aria-label^="Remove"]');
    await expect(remove).toHaveAttribute('hx-target', '#artists-region');
    await expect(remove).toHaveAttribute('hx-swap', 'innerHTML');
    page.once('dialog', dialog => dialog.accept());
    const deleteResponse = page.waitForResponse(response =>
      response.request().method() === 'DELETE' &&
      response.url().endsWith(`/api/artists/${id}`)
    );
    await remove.click();
    const response = await deleteResponse;
    expect(response.status()).toBe(200);
    expect(response.headers()['hx-trigger-after-settle']).toBe('artists-updated');
    const removeMarkup = await response.text();
    const removeShape = await page.evaluate(({ markup, artistID }) => {
      const doc = new DOMParser().parseFromString(markup, 'text/html');
      const root = doc.body.firstElementChild;
      return {
        rootIsArtistsRegion: root?.classList.contains('artists-region') ?? false,
        artistsRegionCount: doc.querySelectorAll('.artists-region').length,
        removedArtistCount: doc.querySelectorAll(`#artist-${artistID}`).length,
        nestedRegionCount: doc.querySelectorAll('.artists-region .artists-region').length
      };
    }, { markup: removeMarkup, artistID: id });
    expect(removeShape).toEqual({
      rootIsArtistsRegion: true,
      artistsRegionCount: 1,
      removedArtistCount: 0,
      nestedRegionCount: 0
    });
    await expect(page.locator(`#artist-${id}`)).toHaveCount(0);
    await expect(page.locator('#artists-region > .artists-region')).toHaveCount(1);
    await expect(page.locator('#artists-region .artists-region .artists-region')).toHaveCount(0);
    await expect(page.locator('#artists-region .empty-state')).toHaveText('No artists being monitored');
    await expect(page.locator('#artists-region .text-secondary')).toHaveText('Add an artist using the button above to track new releases.');
  });

  test('13. Overlapping Remove responses cannot restore an artist removed by a later request', async ({ authenticatedPage: page }) => {
    const firstID = await createArtistViaAPI(page, 'Death');
    const laterID = await createArtistViaAPI(page, 'Napalm Death');
    await page.goto('/artists');
    const firstCard = page.locator(`#artist-${firstID}`);
    const laterCard = page.locator(`#artist-${laterID}`);
    await expect(firstCard).toBeVisible();
    await expect(laterCard).toBeVisible();

    let captureFirstResponse!: () => void;
    const firstResponseCaptured = new Promise<void>(resolve => { captureFirstResponse = resolve; });
    let releaseFirstResponse!: () => void;
    const firstResponseRelease = new Promise<void>(resolve => { releaseFirstResponse = resolve; });
    let firstResponseBody = '';

    await page.route('**/api/artists/*', async route => {
      const request = route.request();
      if (request.method() !== 'DELETE') {
        await route.continue();
        return;
      }

      const response = await route.fetch();
      if (request.url().endsWith(`/api/artists/${firstID}`)) {
        firstResponseBody = await response.text();
        captureFirstResponse();
        await firstResponseRelease;
      }
      await route.fulfill({ response });
    });

    const firstBrowserResponse = page.waitForResponse(response =>
      response.request().method() === 'DELETE' && response.url().endsWith(`/api/artists/${firstID}`)
    );

    try {
      page.once('dialog', dialog => dialog.accept());
      await firstCard.locator('button[aria-label^="Remove"]').click();
      await firstResponseCaptured;

      const staleSnapshotShape = await page.evaluate(({ markup, removedID, stillMonitoredID }) => {
        const doc = new DOMParser().parseFromString(markup, 'text/html');
        const root = doc.body.firstElementChild;
        return {
          rootIsArtistsRegion: root?.classList.contains('artists-region') ?? false,
          artistsRegionCount: doc.querySelectorAll('.artists-region').length,
          firstArtistCount: doc.querySelectorAll(`#artist-${removedID}`).length,
          laterArtistCount: doc.querySelectorAll(`#artist-${stillMonitoredID}`).length
        };
      }, { markup: firstResponseBody, removedID: firstID, stillMonitoredID: laterID });
      expect(staleSnapshotShape).toEqual({
        rootIsArtistsRegion: true,
        artistsRegionCount: 1,
        firstArtistCount: 0,
        laterArtistCount: 1
      });

      const laterBrowserResponse = page.waitForResponse(response =>
        response.request().method() === 'DELETE' && response.url().endsWith(`/api/artists/${laterID}`)
      );
      const laterCanonicalRefresh = page.waitForResponse(response =>
        response.request().method() === 'GET' && response.url().endsWith('/partials/artists')
      );
      page.once('dialog', dialog => dialog.accept());
      await laterCard.locator('button[aria-label^="Remove"]').click();
      const laterResponse = await laterBrowserResponse;
      expect(laterResponse.status()).toBe(200);
      expect(laterResponse.headers()['hx-trigger-after-settle']).toBe('artists-updated');
      const laterRefresh = await laterCanonicalRefresh;
      expect(laterRefresh.status()).toBe(200);
      await expect(page.locator('#artists-region [id^="artist-"]')).toHaveCount(0);
      await expect(page.locator('#artists-region .empty-state')).toHaveText('No artists being monitored');

      const finalCanonicalRefresh = page.waitForResponse(response =>
        response.request().method() === 'GET' && response.url().endsWith('/partials/artists')
      );
      releaseFirstResponse();
      const firstResponse = await firstBrowserResponse;
      expect(firstResponse.status()).toBe(200);
      expect(firstResponse.headers()['hx-trigger-after-settle']).toBe('artists-updated');
      const finalRefresh = await finalCanonicalRefresh;
      expect(finalRefresh.status()).toBe(200);
      const finalMarkup = await finalRefresh.text();
      expect(finalMarkup).toContain('No artists being monitored');
      expect(finalMarkup).toContain('Add an artist using the button above to track new releases.');
      await expect(page.locator('#artists-region [id^="artist-"]')).toHaveCount(0);
      await expect(page.locator('#artists-region > .artists-region')).toHaveCount(1);
      await expect(page.locator('#artists-region .empty-state')).toHaveText('No artists being monitored');
      await expect(page.locator('#artists-region .text-secondary')).toHaveText('Add an artist using the button above to track new releases.');

      const persistedArtists = await listArtists(page);
      expect(persistedArtists.status()).toBe(200);
      const persistedIDs = (await persistedArtists.json()).map((artist: any) => artist.ID);
      expect(persistedIDs).not.toContain(firstID);
      expect(persistedIDs).not.toContain(laterID);
    } finally {
      releaseFirstResponse();
      await page.unroute('**/api/artists/*');
    }
  });
});
