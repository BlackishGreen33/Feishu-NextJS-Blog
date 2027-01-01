import assert from 'node:assert/strict';

import { articleListResponseSchema } from '../src/common/contracts/blog';

export const checkGoApis = async (
  origin: string,
  slug: string,
  marker: string,
) => {
  const response = await fetch(`${origin}/api/blog?search=${marker}`, {
    signal: AbortSignal.timeout(10_000),
  });
  assert.equal(response.status, 200);
  const payload = articleListResponseSchema.parse(
    (await response.json()) as unknown,
  );
  assert(payload.status);
  assert.deepEqual(
    payload.data.posts.map((item) => item.slug),
    [slug],
  );
  assert(
    payload.data.posts[0]?.matchedExcerpt?.includes(marker),
    'Search must match body content',
  );
  const checkApi = async (
    route: string,
    expected: number,
    method = 'GET',
    body?: object,
  ) => {
    const result = await fetch(origin + '/api/' + route, {
      method,
      ...(body
        ? {
            body: JSON.stringify(body),
            headers: { 'Content-Type': 'application/json' },
          }
        : {}),
      signal: AbortSignal.timeout(10000),
    });
    assert.equal(result.status, expected, method + ' ' + route);
    return result;
  };
  await checkApi('missing-endpoint', 404);
  await checkApi('blog', 405, 'POST');
  await checkApi('contact', 405);
  for (const [route, allow] of [
    ['blog', 'GET, HEAD, OPTIONS'],
    ['contact', 'OPTIONS, POST'],
  ] as const) {
    const options = await checkApi(route, 204, 'OPTIONS');
    assert.equal(options.headers.get('allow'), allow);
  }
  const list = await checkApi('blog?featured=true&per_page=1&page=2', 200);
  const featured = articleListResponseSchema.parse(
    (await list.json()) as unknown,
  );
  assert(featured.status);
  assert.equal(featured.data.total_posts, 1);
  assert.equal(featured.data.page, 1);
  assert.deepEqual(
    featured.data.featured_posts.map((post) => post.slug),
    [slug],
  );
  const method = await checkApi('chat', 405);
  assert.equal(method.headers.get('allow'), 'POST');
  assert.deepEqual(await method.json(), { error: 'Method Not Allowed' });
  await checkApi('chat', 400, 'POST', { prompt: '  ' });
  const stream = await checkApi('chat', 200, 'POST', {
    prompt: marker,
    stream: true,
  });
  assert.match(stream.headers.get('content-type') || '', /^text\/event-stream/);
  const events = await stream.text();
  assert(
    events.includes('MINIMAX_API_KEY') && events.endsWith('data: [DONE]\n\n'),
  );
  assert.deepEqual(await (await checkApi('projects', 200)).json(), {
    status: true,
    data: [],
  });
  assert.deepEqual(await (await checkApi('learn?slug=missing', 200)).json(), {
    count: 0,
  });
  assert.deepEqual(
    await (await checkApi('content?category=missing', 200)).json(),
    { data: [] },
  );
  await checkApi('content?category=..%2F..', 400);
  const guestbook = await checkApi('guestbook/messages', 200);
  assert.deepEqual(await guestbook.json(), {
    configured: false,
    hasMore: false,
    messages: [],
    nextCursor: null,
    viewer: { canModerate: false, isAuthenticated: false },
  });
  await checkApi('guestbook/messages', 503, 'POST', {
    message: 'Smoke fixture',
  });
  await checkApi('guestbook/messages/smoke', 503, 'DELETE');
  await checkApi('guestbook/messages/smoke/moderation', 503, 'PATCH', {
    status: 'hidden',
  });
  await checkApi('cron/feishu-sync', 401);
  await checkApi('webhooks/feishu', 503, 'POST', {});
  await checkApi('queues/feishu-sync', 200);
  await checkApi('logo?key=missing', 404);
  await checkApi('contact', 500, 'POST', {});
  for (const route of [
    'available-devices',
    'now-playing',
    'read-stats',
    'github?type=none',
    'comments?post_id=1',
  ]) {
    await checkApi(route, 200);
  }
};
