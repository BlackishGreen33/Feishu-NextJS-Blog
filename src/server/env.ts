import { getPublicEnv } from '@/common/config/env';

const normalizeEnv = (value?: string | null) => value?.trim() || '';

export const getServerEnv = () => {
  const publicEnv = getPublicEnv();

  return {
    blobReadWriteToken: normalizeEnv(process.env.BLOB_READ_WRITE_TOKEN),
    firebaseAdmin: {
      clientEmail: normalizeEnv(process.env.FIREBASE_ADMIN_CLIENT_EMAIL),
      privateKey: normalizeEnv(process.env.FIREBASE_ADMIN_PRIVATE_KEY).replace(
        /\\n/g,
        '\n',
      ),
      projectId: normalizeEnv(process.env.FIREBASE_ADMIN_PROJECT_ID),
    },
    githubTokens: {
      personal: normalizeEnv(process.env.GITHUB_READ_USER_TOKEN_PERSONAL),
    },
    isVercel: Boolean(process.env.VERCEL),
    publicEnv,
  };
};
