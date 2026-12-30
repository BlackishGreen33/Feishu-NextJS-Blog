'use client';

import Breakline from '@/common/components/breakline';
import { GITHUB_ACCOUNTS } from '@/common/contracts/github';

import CodingActivity from './coding-activity/coding-activity';
import Contributions from './contributions/contributions';

const Dashboard = () => {
  return (
    <>
      <CodingActivity />
      <Breakline className='mt-10 mb-8' />
      <div className='space-y-10'>
        {GITHUB_ACCOUNTS?.filter((account) => account?.is_active).map(
          (account, index) => (
            <Contributions
              key={index}
              username={account?.username}
              type={account?.type}
              endpoint={account?.endpoint}
            />
          ),
        )}
      </div>
    </>
  );
};

export default Dashboard;
