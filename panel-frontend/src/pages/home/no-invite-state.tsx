const NO_INVITE_CONTENT = {
  title: 'APADCode',
  subtitle: 'Interview coding panel',
  description: 'Open your invite link from email to start an interview session.',
  hint: 'This page is available without an invite code, but joining a session requires a valid invite link.',
} as const;

export const NoInviteState = () => {
  return (
    <div className="h-screen w-screen flex items-center justify-center bg-gray-900">
      <div className="text-center space-y-6 max-w-lg w-full px-6">
        <h1 className="text-5xl font-bold text-white mb-2">{NO_INVITE_CONTENT.title}</h1>
        <p className="text-lg text-gray-400">{NO_INVITE_CONTENT.subtitle}</p>
        <div className="bg-gray-800/60 border border-gray-700 rounded-xl p-6 text-left">
          <p className="text-sm text-gray-200">{NO_INVITE_CONTENT.description}</p>
          <p className="text-xs text-gray-400 mt-3">{NO_INVITE_CONTENT.hint}</p>
        </div>
      </div>
    </div>
  );
};
