import { useState, useEffect, useMemo, useRef } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { Allotment } from 'allotment';
import 'allotment/dist/style.css';
import { InviteError, MonacoEditor, ProblemShow, TerminalBar, TerminalOutput } from '../../components';
import { PanelLayout } from './layout';
import { evaluateInterview, getCandidateInviteProblem, getCandidateInviteSession, getCandidateInviteTest, getCodeByLanguage, joinSession, runCode, type Problem } from '../../apis/panel';
import { useLiveKitRoom } from '../../hooks';
import { livekitClient } from '../../utils/livekit';
import { INVITE_TOKEN_KEY } from '../../constants/storage';

const MONACO_LANGUAGE_MAP: Record<string, string> = {
  python: 'python',
  javascript: 'javascript',
  typescript: 'typescript',
  java: 'java',
  cpp: 'cpp',
  c: 'c',
  go: 'go',
  rust: 'rust',
  ruby: 'ruby',
  php: 'php',
};

export const PanelPage = () => {
  const location = useLocation();
  const navigate = useNavigate();
  const [livekitData, setLivekitData] = useState<{ room_name: string; token: string; url: string } | undefined>(
    location.state?.livekit as { room_name: string; token: string; url: string } | undefined
  );
  const inviteToken = ((location.state?.inviteToken as string | undefined) || sessionStorage.getItem(INVITE_TOKEN_KEY) || '').trim();
  const { status: roomStatus, error: roomError, connect, room } = useLiveKitRoom();
  const [isJoiningRoom, setIsJoiningRoom] = useState(false);
  const hasJoinedRef = useRef(false);
  
  const [problem, setProblem] = useState<Problem | null>(location.state?.problem as Problem | null);
  const [testName, setTestName] = useState<string | null>(location.state?.testName || null);
  const [allowInterviewerResults, setAllowInterviewerResults] = useState<boolean>(
    location.state?.allowInterviewerResults ?? true
  );
  const [problemSummaries, setProblemSummaries] = useState<{ id: string; title: string }[]>(
    (location.state?.problemSummaries as { id: string; title: string }[]) || []
  );
  const [selectedProblemId, setSelectedProblemId] = useState<string | null>(
    (location.state?.selectedProblemId as string | null) || null
  );
  const [inviteChecking, setInviteChecking] = useState(true);
  const [inviteValid, setInviteValid] = useState(true);
  const [code, setCode] = useState('');
  const [selectedLanguage, setSelectedLanguage] = useState('python');
  const [isLoading, setIsLoading] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [terminalOutput, setTerminalOutput] = useState('');
  const [terminalError, setTerminalError] = useState<string | null>(null);
  const [isRunning, setIsRunning] = useState(false);
  const [executionTime, setExecutionTime] = useState<number | null>(null);
  const [executionResult, setExecutionResult] = useState<'success' | 'failed' | null>(null);

  useEffect(() => {
    if (!inviteToken) {
      setInviteValid(false);
      setInviteChecking(false);
      return;
    }

    setInviteChecking(true);
    getCandidateInviteSession(inviteToken)
      .then(() => {
        setInviteValid(true);
      })
      .catch(() => {
        sessionStorage.removeItem(INVITE_TOKEN_KEY);
        setInviteValid(false);
      })
      .finally(() => setInviteChecking(false));
  }, [inviteToken]);

  const availableLanguages = useMemo(() => {
    return ['python', 'javascript', 'typescript', 'java', 'cpp'];
  }, [problem]);

  const loadProblem = async (problemId: string, language?: string) => {
    if (!inviteToken) {
      setError('Missing invite token');
      return;
    }
    const lang = language || selectedLanguage;
    setIsLoading(true);
    setError(null);
    try {
      const problemData = await getCandidateInviteProblem(inviteToken, problemId);
      setProblem(problemData);

      const codeContent = getCodeByLanguage(problemData, lang);
      setCode(codeContent || '# Code not available for this language');
    } catch (err) {
      setError(err instanceof Error ? err.message : 'Failed to load problem');
      console.error('Failed to fetch problem:', err);
    } finally {
      setIsLoading(false);
    }
  };

  useEffect(() => {
    if (problem) {
      const codeContent = getCodeByLanguage(problem, selectedLanguage);
      setCode(codeContent || '# Code not available for this language');
    }
  }, [problem, selectedLanguage]);

  useEffect(() => {
    if (!inviteToken || inviteChecking) {
      return;
    }

    if (problemSummaries.length > 0) {
      if (!selectedProblemId) {
        setSelectedProblemId(problemSummaries[0]?.id || null);
      }
      return;
    }

    getCandidateInviteTest(inviteToken)
      .then((data) => {
        setTestName(data.testName);
        setAllowInterviewerResults(data.allowInterviewerResults ?? true);
        if (data.problems.length === 0) {
          setError('No problems available for this test');
          return;
        }
        const summaries = data.problems.map((p) => ({ id: p.id, title: p.title }));
        setProblemSummaries(summaries);
        if (!selectedProblemId && data.problems[0]?.id) {
          setSelectedProblemId(data.problems[0].id);
        }
      })
      .catch((err) => {
        const msg = err instanceof Error ? err.message : 'Failed to load test';
        setError(msg);
      });
  }, [inviteToken, inviteChecking, problemSummaries.length, selectedProblemId]);

  useEffect(() => {
    if (!selectedProblemId) {
      return;
    }
    loadProblem(selectedProblemId, selectedLanguage);
  }, [selectedProblemId]);

  useEffect(() => {
    if (livekitData || !inviteToken || !selectedProblemId || isJoiningRoom || hasJoinedRef.current) {
      return;
    }

    let isMounted = true;
    setIsJoiningRoom(true);

    joinSession(selectedProblemId, inviteToken)
      .then((data) => {
        if (!isMounted) return;
        hasJoinedRef.current = true;
        setLivekitData(data);
        return connect(
          {
            url: data.url,
            token: data.token,
            roomName: data.room_name,
          },
          {
            roomId: data.room_name,
            problemId: problem?.id,
            problemTitle: problem?.title,
            language: selectedLanguage,
            url: data.url,
          }
        );
      })
      .catch((err) => {
        if (!isMounted) return;
        console.error('Failed to join LiveKit session:', err);
        setError(err instanceof Error ? err.message : 'Failed to join LiveKit session');
      })
      .finally(() => {
        if (!isMounted) return;
        setIsJoiningRoom(false);
      });

    return () => {
      isMounted = false;
    };
  }, [inviteToken, selectedProblemId, isJoiningRoom, livekitData, connect, problem?.id, problem?.title, selectedLanguage]);

  useEffect(() => {
    if (!livekitData) {
      return;
    }

    let isMounted = true;

    connect(
      {
        url: livekitData.url,
        token: livekitData.token,
        roomName: livekitData.room_name,
      },
      {
        roomId: livekitData.room_name,
        problemId: problem?.id,
        problemTitle: problem?.title,
        language: selectedLanguage,
        url: livekitData.url,
      }
    ).catch((err) => {
      if (isMounted) {
        console.error('Failed to connect to LiveKit room:', err);
      }
    });

    return () => {
      isMounted = false;
    };
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [livekitData?.room_name]);

  const handleLanguageChange = async (language: string) => {
    setSelectedLanguage(language);
    if (selectedProblemId) {
      await loadProblem(selectedProblemId, language);
    }
  };

  const handleCodeChange = (value: string | undefined) => {
    setCode(value ?? '');
  };

  const handleRunCode = async () => {
    if (!code || !code.trim()) {
      setTerminalError('No code to run');
      setTerminalOutput('');
      setExecutionResult(null);
      setExecutionTime(null);
      return;
    }

    setIsRunning(true);
    setTerminalError(null);
    setTerminalOutput('');
    setExecutionResult(null);
    setExecutionTime(null);

    const startTime = performance.now();

    try {
      const response = await runCode(code, selectedLanguage, inviteToken);
      const endTime = performance.now();
      const elapsed = endTime - startTime;

      const runSuccess = response.success;
      const runOutput = response.output || '';
      const runError = response.error || null;

      if (runSuccess) {
        setTerminalOutput(runOutput || 'Code executed successfully (no output)');
        setTerminalError(null);
        setExecutionResult('success');
      } else {
        setTerminalError(runError || 'Code execution failed');
        setTerminalOutput('');
        setExecutionResult('failed');
      }
      setExecutionTime(elapsed);

      if (room && roomStatus === 'connected') {
        try {
          const remoteParticipants = Array.from(room.remoteParticipants.values());
          if (remoteParticipants.length > 0) {
            const agentParticipant = remoteParticipants.find(
              p => p.identity.startsWith('agent') || p.isAgent
            ) || remoteParticipants[0];

            const payload = JSON.stringify({
              code: code,
              language: selectedLanguage,
              success: runSuccess,
              output: runOutput,
              error: runError,
            });

            await room.localParticipant.performRpc({
              destinationIdentity: agentParticipant.identity,
              method: 'evaluate_code_run',
              payload: payload,
            });
          }
        } catch (rpcErr) {
          console.warn('Failed to send code run to evaluator agent:', rpcErr);
        }
      }
    } catch (err) {
      const endTime = performance.now();
      const elapsed = endTime - startTime;
      const errorMessage = err instanceof Error ? err.message : 'Failed to run code';
      setTerminalError(errorMessage);
      setTerminalOutput('');
      setExecutionResult('failed');
      setExecutionTime(elapsed);
      console.error('Failed to run code:', err);
    } finally {
      setIsRunning(false);
    }
  };

  const handleEvaluate = async () => {
    if (!room || roomStatus !== 'connected') {
      console.warn('Room not connected, cannot evaluate code');
      return;
    }

    if (!code || !code.trim()) {
      console.warn('No code to evaluate');
      return;
    }

    if (!livekitData?.room_name) {
      console.error('No room name available');
      return;
    }

    try {
      const remoteParticipants = Array.from(room.remoteParticipants.values());
      if (remoteParticipants.length === 0) {
        console.warn('No agent participant found');
        return;
      }

      const agentParticipant = remoteParticipants.find(
        p => p.identity.startsWith('agent') || p.isAgent
      ) || remoteParticipants[0];

      const payload = JSON.stringify({
        code: code,
        language: selectedLanguage,
      });

      const response = await room.localParticipant.performRpc({
        destinationIdentity: agentParticipant.identity,
        method: 'evaluate_code',
        payload: payload,
      });

      const result = JSON.parse(response);
      if (result.error) {
        console.error('Code evaluation error:', result.error);
        navigate('/test-result', {
          state: {
            error: result.error,
            problem: problem,
            inviteToken,
          }
        });
      } else {
        console.log('Code evaluation started:', result);
        navigate('/test-result', {
          state: {
            isLoading: true,
            roomName: livekitData.room_name,
            problem: problem,
            inviteToken,
          }
        });
      }
    } catch (err) {
      console.error('Failed to send code for evaluation:', err);
      navigate('/test-result', {
        state: {
          error: err instanceof Error ? err.message : 'Failed to send code for evaluation',
          problem: problem,
          inviteToken,
        }
      });
    }
  };

  const handleFinish = async () => {
    if (!livekitData?.room_name) {
      console.error('No room name available');
      return;
    }

    if (!allowInterviewerResults) {
      try {
        await livekitClient.disconnect();
      } catch (err) {
        console.error('Failed to disconnect from room:', err);
      }
      if (inviteToken) {
        void evaluateInterview(livekitData.room_name, inviteToken).catch((err) => {
          console.error('Failed to trigger evaluation:', err);
        });
      }
      navigate('/test-result', {
        state: {
          skipEvaluation: true,
          roomName: livekitData.room_name,
          problem: problem,
          inviteToken,
        }
      });
      return;
    }

    try {
      await livekitClient.disconnect();
    } catch (err) {
      console.error('Failed to disconnect from room:', err);
    }

    navigate('/test-result', {
      state: {
        isLoading: true,
        roomName: livekitData.room_name,
        problem: problem,
        inviteToken,
      }
    });
  };

  if (inviteChecking) {
    return (
      <div className="h-screen w-screen flex items-center justify-center bg-gray-900">
        <p className="text-sm text-gray-500">Validating invite...</p>
      </div>
    );
  }

  if (!inviteValid) {
    return (
      <InviteError
        message="Your session token is missing or invalid. Please use the invite link again."
      />
    );
  }

  const monacoLanguage = MONACO_LANGUAGE_MAP[selectedLanguage] || selectedLanguage;

  return (
    <PanelLayout 
      isLoading={isLoading}
      selectedLanguage={selectedLanguage}
      onLanguageChange={handleLanguageChange}
      availableLanguages={availableLanguages}
      testName={testName || undefined}
      problems={problemSummaries}
      selectedProblemId={selectedProblemId || undefined}
      onProblemChange={(problemId) => setSelectedProblemId(problemId)}
      roomStatus={roomStatus}
      roomError={roomError}
      onEvaluate={livekitData && allowInterviewerResults ? handleEvaluate : undefined}
      onFinish={livekitData ? handleFinish : undefined}
    >
      <Allotment 
        defaultSizes={[20, 80]} 
        className="w-full h-full"
        vertical={false}
      >
        <Allotment.Pane minSize={200}>
          {error ? (
            <div className="h-full w-full bg-gray-800 text-gray-100 overflow-auto problem-scrollbar">
              <div className="p-6 flex items-center justify-center h-full">
                <div className="text-red-400">Error: {error}</div>
              </div>
            </div>
          ) : (
            <ProblemShow problem={problem} isLoading={isLoading} />
          )}
        </Allotment.Pane>
        <Allotment.Pane minSize={300}>
          <Allotment
            defaultSizes={[70, 30]}
            className="w-full h-full"
            vertical={true}
          >
            <Allotment.Pane minSize={200}>
              <MonacoEditor
                value={code}
                onChange={handleCodeChange}
                language={monacoLanguage}
                theme="vs-dark"
                height="100%"
              />
            </Allotment.Pane>
            <Allotment.Pane minSize={40}>
              <Allotment
                defaultSizes={[8, 92]}
                className="w-full h-full"
                vertical={true}
              >
                <Allotment.Pane minSize={40} maxSize={40}>
                  <TerminalBar
                    onRun={handleRunCode}
                    isRunning={isRunning}
                    executionTime={executionTime}
                    result={executionResult}
                  />
                </Allotment.Pane>
                <Allotment.Pane minSize={100}>
                  <TerminalOutput
                    output={terminalOutput}
                    error={terminalError}
                  />
                </Allotment.Pane>
              </Allotment>
            </Allotment.Pane>
          </Allotment>
        </Allotment.Pane>
      </Allotment>
    </PanelLayout>
  );
};
