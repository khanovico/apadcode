import { useNavigate } from 'react-router-dom';

type InviteErrorProps = {
  title?: string;
  message?: string;
};

export const InviteError = ({
  title = 'Invalid invite link',
  message = 'This invite link is missing or no longer valid.',
}: InviteErrorProps) => {
  const navigate = useNavigate();

  return (
    <div className="h-screen w-screen flex items-center justify-center bg-gray-900">
      <div className="text-center space-y-6 max-w-md w-full px-6">
        <h1 className="text-4xl font-bold text-white">{title}</h1>
        <p className="text-base text-gray-400">{message}</p>
        <button
          onClick={() => navigate('/')}
          className="px-6 py-3 bg-gray-800 hover:bg-gray-700 text-white rounded-lg text-base font-semibold transition-colors"
        >
          Back to invite
        </button>
      </div>
    </div>
  );
};
