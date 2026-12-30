import useSWR from 'swr';

import { fetchValidated } from '@/common/lib/fetcher';

import NowPlayingBar from './now-playing-bar';
import NowPlayingCard from './now-playing-card';
import { deviceSchema, nowPlayingSchema } from './spotify-schema';

const NowPlayingDock = () => {
  const { data: playingData } = useSWR('/api/now-playing', (url: string) =>
    fetchValidated(url, nowPlayingSchema.nullable().parse),
  );
  const { data: devicesData = [] } = useSWR(
    '/api/available-devices',
    (url: string) => fetchValidated(url, deviceSchema.array().parse),
  );

  if (!playingData?.songUrl) {
    return null;
  }

  return (
    <>
      <NowPlayingBar devicesData={devicesData} playingData={playingData} />
      <NowPlayingCard playingData={playingData} />
    </>
  );
};

export default NowPlayingDock;
