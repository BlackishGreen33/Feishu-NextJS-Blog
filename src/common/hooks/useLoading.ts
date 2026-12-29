import { useEffect, useState } from 'react';
import { useRouter } from 'next/router';

const useLoading = () => {
  const [isLoading, setIsLoading] = useState(true);
  const router = useRouter();

  useEffect(() => {
    // Readiness is an external Router signal; preserve the loading latch after the first ready event.
    if (router.isReady) {
      // oxlint-disable-next-line react/set-state-in-effect
      setIsLoading(false);
    }
  }, [router.isReady]);

  return isLoading;
};

export default useLoading;
