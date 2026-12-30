import { BlobNotFoundError, head } from '@vercel/blob';
import fs from 'fs/promises';
import path from 'path';

import { articleIndexSchema, articleSchema } from '@/common/schemas/blog';
import { getServerEnv } from '@/server/env';

const SEEDED_DATA_DIR = path.join(process.cwd(), 'data', 'feishu-blog');
const LOCAL_CACHE_DATA_DIR = path.join(process.cwd(), '.cache', 'feishu-blog');
const BLOB_JSON_CACHE_TTL_MS = 60 * 1000;

type LocalJsonCacheEntry = {
  mtimeMs: number;
  size: number;
  value: unknown;
};

type BlobJsonCacheEntry = {
  expiresAt: number;
  value: unknown;
};

const localJsonCache = new Map<string, LocalJsonCacheEntry>();
const blobJsonCache = new Map<string, BlobJsonCacheEntry>();

const readJsonFile = async <T>(
  filePath: string,
  parse: (value: unknown) => T,
) => {
  try {
    const stat = await fs.stat(filePath);
    const cached = localJsonCache.get(filePath);

    if (cached?.mtimeMs === stat.mtimeMs && cached.size === stat.size) {
      return parse(cached.value);
    }

    const content = await fs.readFile(filePath, 'utf8');
    const raw: unknown = JSON.parse(content);
    const value = parse(raw);

    localJsonCache.set(filePath, {
      mtimeMs: stat.mtimeMs,
      size: stat.size,
      value,
    });

    return value;
  } catch (error) {
    if (
      typeof error === 'object' &&
      error !== null &&
      'code' in error &&
      error.code === 'ENOENT'
    ) {
      localJsonCache.delete(filePath);
      return null;
    }

    throw error;
  }
};

const isBlobNotFoundError = (error: unknown) =>
  error instanceof BlobNotFoundError ||
  (typeof error === 'object' &&
    error !== null &&
    'name' in error &&
    error.name === 'BlobNotFoundError');

const readBlobJson = async <T>(
  pathname: string,
  parse: (value: unknown) => T,
) => {
  const cached = blobJsonCache.get(pathname);

  if (cached && cached.expiresAt > Date.now()) {
    return cached.value === null ? null : parse(cached.value);
  }

  try {
    const metadata = await head(pathname);
    const response = await fetch(metadata.url, { cache: 'no-store' });

    if (!response.ok) {
      throw new Error(`Failed to fetch blob ${pathname}: ${response.status}`);
    }

    const raw: unknown = await response.json();
    const value = parse(raw);

    blobJsonCache.set(pathname, {
      expiresAt: Date.now() + BLOB_JSON_CACHE_TTL_MS,
      value,
    });

    return value;
  } catch (error) {
    if (isBlobNotFoundError(error)) {
      blobJsonCache.set(pathname, {
        expiresAt: Date.now() + BLOB_JSON_CACHE_TTL_MS,
        value: null,
      });

      return null;
    }

    throw error;
  }
};

// Pages Router renders articles at build time and during ISR, without a running API server.
const readArtifact = async <T>(name: string, parse: (value: unknown) => T) => {
  const { isVercel, blobReadWriteToken } = getServerEnv();
  if (isVercel && blobReadWriteToken) {
    return readBlobJson('feishu-blog/' + name, parse);
  }
  return (
    (await readJsonFile(path.join(LOCAL_CACHE_DATA_DIR, name), parse)) ??
    readJsonFile(path.join(SEEDED_DATA_DIR, name), parse)
  );
};

export const readIndex = () =>
  readArtifact('index.json', articleIndexSchema.parse);
export const readArticle = (slug: string) =>
  readArtifact('articles/' + slug + '.json', articleSchema.parse);
