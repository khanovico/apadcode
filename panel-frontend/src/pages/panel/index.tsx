import { useState, useEffect, useMemo, useRef } from 'react';
import { useLocation, useNavigate } from 'react-router-dom';
import { Allotment } from 'allotment';
import 'allotment/dist/style.css';
import { InviteError, MonacoEditor, ProblemShow, TerminalBar, TerminalOutput } from '../../components';
import { PanelLayout } from './layout';
import { evaluateInterview, getCandidateInviteProblem, getCandidateInviteSession, getCandidateInviteTest, getCodeByLanguage, joinSession, runCode, updateRoomProblem, type Problem } from '../../apis/panel';
import { useLiveKitRoom } from '../../hooks';
import { livekitClient } from '../../utils/livekit';
import { INVITE_TOKEN_KEY } from '../../constants/storage';

const MONACO_LANGUAGE_MAP: Record<string, string> = {
  python: 'python',
  javascript: 'javascript',
  java: 'java',
  cpp: 'cpp',
  c: 'c',
  go: 'go',
  rust: 'rust',
  ruby: 'ruby',
  php: 'php',
};

/////////////////////////////////////////////////////////////////////
/////// TODO:
/////// This should not be used (as a hard limit) for the executable lanaguage choices
/////// Language list should be strictly provided by the problem itself.
/////////////////////////////////////////////////////////////////////
const EXECUTION_LANGUAGE_SET = new Set(['python', 'javascript']);

export const PanelPage = () => {
  const location = useLocation();
  const navigate = useNavigate();
  const [livekitData, setLivekitData] = useState<{ room_name: string; token: string; url: string } | undefined>(
    location.state?.livekit as { room_name: string; token: string; url: string } | undefined
  );
  const inviteToken = ((location.state?.inviteToken as string | undefined) || sessionStorage.getItem(INVITE_TOKEN_KEY) || '').trim();
  const { status: roomStatus, error: roomError, connect, room, agentState, runEnabled } = useLiveKitRoom();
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
  const [interviewStartedAtMs, setInterviewStartedAtMs] = useState<number | null>(null);
  const [nowMs, setNowMs] = useState<number>(() => Date.now());
  const lastActiveProblemIdRef = useRef<string | null>(null);
  const reconnectTimerRef = useRef<number | null>(null);
  const reconnectAttemptRef = useRef(0);
  const reconnectInFlightRef = useRef(false);
  const interviewClosedRef = useRef(false);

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

  useEffect(() => {
    const warningMessage = 'Refreshing or leaving this page will terminate the interview and you may not be able to rejoin.';
    const handleBeforeUnload = (event: BeforeUnloadEvent) => {
      if (interviewClosedRef.current) {
        return;
      }
      event.preventDefault();
      event.returnValue = warningMessage;
    };

    window.addEventListener('beforeunload', handleBeforeUnload);
    return () => {
      window.removeEventListener('beforeunload', handleBeforeUnload);
    };
  }, []);

  const availableLanguages = useMemo(() => {
    if (!problem?.languages || problem.languages.length === 0) {
      return [];
    }
    return Array.from(
      new Set(
        problem.languages
          .filter((lang) => lang.code && lang.code.trim())
          .map((lang) => (lang.language || '').trim().toLowerCase())
          .filter((lang) => EXECUTION_LANGUAGE_SET.has(lang)),
      ),
    );
  }, [problem?.languages]);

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
    if (!problem) return;
    const codeContent = getCodeByLanguage(problem, selectedLanguage);
    setCode(codeContent || '# Code not available for this language');
  }, [problem, selectedLanguage]);

  useEffect(() => {
    if (!problem?.languages || problem.languages.length === 0) {
      return;
    }
    const languages = problem.languages
      .filter((lang) => lang.code && lang.code.trim())
      .map((lang) => (lang.language || '').trim().toLowerCase())
      .filter((lang) => EXECUTION_LANGUAGE_SET.has(lang));
    if (languages.length === 0) {
      setSelectedLanguage('python');
      return;
    }
    if (!languages.includes(selectedLanguage)) {
      setSelectedLanguage(languages[0]);
    }
  }, [problem?.languages, selectedLanguage]);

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
    if (!livekitData?.room_name || !selectedProblemId || !inviteToken || roomStatus !== 'connected') {
      return;
    }
    if (lastActiveProblemIdRef.current === selectedProblemId) {
      return;
    }
    lastActiveProblemIdRef.current = selectedProblemId;
    updateRoomProblem(livekitData.room_name, selectedProblemId, inviteToken).catch((err) => {
      console.error('Failed to update room metadata:', err);
    });
  }, [livekitData?.room_name, selectedProblemId, inviteToken, roomStatus]);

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

  useEffect(() => {
    if (reconnectTimerRef.current !== null) {
      window.clearTimeout(reconnectTimerRef.current);
      reconnectTimerRef.current = null;
    }
    if (!livekitData || !inviteToken || !selectedProblemId || inviteChecking || !inviteValid || isJoiningRoom) {
      reconnectAttemptRef.current = 0;
      return;
    }
    if (interviewClosedRef.current || agentState === 'left_room') {
      reconnectAttemptRef.current = 0;
      return;
    }
    if (roomStatus !== 'error' && roomStatus !== 'disconnected') {
      reconnectAttemptRef.current = 0;
      return;
    }
    const roomErrorNormalized = (roomError || '').toLowerCase();
    if (roomErrorNormalized.includes('microphone permission required')) {
      reconnectAttemptRef.current = 0;
      return;
    }
    if (reconnectInFlightRef.current) {
      return;
    }

    const attempt = reconnectAttemptRef.current + 1;
    const delayMs = Math.min(1000 * (2 ** (attempt - 1)), 8000);
    reconnectTimerRef.current = window.setTimeout(() => {
      reconnectInFlightRef.current = true;
      const tryReconnect = async () => {
        try {
          await connect(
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
            },
          );
          reconnectAttemptRef.current = 0;
          return;
        } catch {
          const refreshed = await joinSession(selectedProblemId, inviteToken);
          if (interviewClosedRef.current) {
            return;
          }
          setLivekitData(refreshed);
          await connect(
            {
              url: refreshed.url,
              token: refreshed.token,
              roomName: refreshed.room_name,
            },
            {
              roomId: refreshed.room_name,
              problemId: problem?.id,
              problemTitle: problem?.title,
              language: selectedLanguage,
              url: refreshed.url,
            },
          );
          reconnectAttemptRef.current = 0;
        }
      };
      tryReconnect()
        .catch((err) => {
          reconnectAttemptRef.current = attempt;
          console.error('Reconnect attempt failed:', err);
        })
        .finally(() => {
          reconnectInFlightRef.current = false;
        });
    }, delayMs);

    return () => {
      if (reconnectTimerRef.current !== null) {
        window.clearTimeout(reconnectTimerRef.current);
        reconnectTimerRef.current = null;
      }
    };
  }, [
    agentState,
    connect,
    inviteChecking,
    inviteToken,
    inviteValid,
    isJoiningRoom,
    livekitData,
    problem?.id,
    problem?.title,
    roomError,
    roomStatus,
    selectedLanguage,
    selectedProblemId,
  ]);

  useEffect(() => {
    if (roomStatus === 'connected' && interviewStartedAtMs === null) {
      setInterviewStartedAtMs(Date.now());
    }
  }, [roomStatus, interviewStartedAtMs]);

  useEffect(() => {
    const timer = window.setInterval(() => {
      setNowMs(Date.now());
    }, 1000);

    return () => {
      window.clearInterval(timer);
    };
  }, []);

  const elapsedSeconds = useMemo(() => {
    if (interviewStartedAtMs === null) {
      return 0;
    }
    return Math.max(0, Math.floor((nowMs - interviewStartedAtMs) / 1000));
  }, [interviewStartedAtMs, nowMs]);

  const timeLeftSeconds = useMemo(() => {
    const limitMinutes = problem?.timeLimitMinutes;
    if (typeof limitMinutes !== 'number' || Number.isNaN(limitMinutes) || limitMinutes <= 0) {
      return null;
    }
    return Math.max(0, limitMinutes * 60 - elapsedSeconds);
  }, [problem?.timeLimitMinutes, elapsedSeconds]);

  const handleLanguageChange = async (language: string) => {
    setSelectedLanguage(language);
    if (!problem) return;
    const codeContent = getCodeByLanguage(problem, language);
    setCode(codeContent || '# Code not available for this language');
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

    if (!runEnabled) {
      setTerminalError('The interviewer has not enabled coding yet.');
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
      if (!selectedProblemId) {
        setTerminalError('No problem selected');
        setTerminalOutput('');
        setExecutionResult('failed');
        return;
      }
      const response = await runCode(code, selectedLanguage, selectedProblemId, inviteToken);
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
    if (!livekitData?.room_name) {
      console.error('No room name available');
      return;
    }
    interviewClosedRef.current = true;

    navigate('/test-result', {
      state: {
        resultEmailPending: allowInterviewerResults,
        skipEvaluation: !allowInterviewerResults,
        roomName: livekitData.room_name,
        problem: problem,
        inviteToken,
      }
    });

    void evaluateInterview(livekitData.room_name, inviteToken).catch((err) => {
      console.error('Failed to request evaluation:', err);
    });
  };

  const handleFinish = async () => {
    if (!livekitData?.room_name) {
      console.error('No room name available');
      return;
    }
    interviewClosedRef.current = true;

    try {
      await livekitClient.disconnect();
    } catch (err) {
      console.error('Failed to disconnect from room:', err);
    }

    navigate('/test-result', {
      state: {
        resultEmailPending: allowInterviewerResults,
        skipEvaluation: !allowInterviewerResults,
        roomName: livekitData.room_name,
        problem: problem,
        inviteToken,
      }
    });

    void evaluateInterview(livekitData.room_name, inviteToken).catch((err) => {
      console.error('Failed to request evaluation:', err);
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
      agentState={agentState}
      onEvaluate={livekitData && allowInterviewerResults ? handleEvaluate : undefined}
      onFinish={livekitData ? handleFinish : undefined}
      timeLeftSeconds={timeLeftSeconds}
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
                defaultSizes={[7, 93]}
                className="w-full h-full"
                vertical={true}
              >
                <Allotment.Pane minSize={34} maxSize={34}>
                  <TerminalBar
                    onRun={handleRunCode}
                    isRunning={isRunning}
                    runEnabled={runEnabled}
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
