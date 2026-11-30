import React, { useEffect, useState } from 'react';
import { ProcessResponse } from './api/client';
import {
  RUMO_NOTICE_STORAGE_KEY,
  WelcomeNoticeModal,
} from './components/WelcomeNoticeModal';
import { CindactaPage } from './pages/CindactaPage';
import { DashboardPage } from './pages/DashboardPage';
import { HomePage } from './pages/HomePage';
import { RulesPage } from './pages/RulesPage';
import { WikiPage } from './pages/WikiPage';

type Route =
  | { name: 'home' }
  | { name: 'wiki' }
  | { name: 'cindacta'; fir: string }
  | { name: 'rules'; fir: string }
  | { name: 'dashboard'; fir: string };

const slugToFIR: Record<string, string> = {
  cindacta1: 'SBBS',
  cindacta2: 'SBCW',
  cindacta3: 'SBRE',
  cindacta4: 'SBAZ',
  sbbs: 'SBBS',
  sbcw: 'SBCW',
  sbre: 'SBRE',
  sbaz: 'SBAZ',
};

function parseRoute(pathname: string): Route {
  const clean = pathname.replace(/\/+$/, '') || '/';
  if (clean === '/' || clean === '') return { name: 'home' };
  if (clean === '/wiki') return { name: 'wiki' };

  const parts = clean.split('/').filter(Boolean);
  if (parts[0] === 'cindacta' && parts[1]) {
    const fir = slugToFIR[parts[1].toLowerCase()];
    if (fir) {
      if (parts[2] === 'dashboard') return { name: 'dashboard', fir };
      if (parts[2] === 'rules') return { name: 'rules', fir };
      return { name: 'cindacta', fir };
    }
  }
  // Compatibilidade com rotas legadas /cindacta1 .. /cindacta4
  if (parts.length === 1 && slugToFIR[parts[0].toLowerCase()]) {
    return { name: 'cindacta', fir: slugToFIR[parts[0].toLowerCase()] };
  }
  return { name: 'home' };
}

function shouldShowInitialNotice(): boolean {
  try {
    return window.localStorage.getItem(RUMO_NOTICE_STORAGE_KEY) !== '1';
  } catch {
    return true;
  }
}

export const App: React.FC = () => {
  const [route, setRoute] = useState<Route>(() => parseRoute(window.location.pathname));
  const [activeResult, setActiveResult] = useState<ProcessResponse | null>(null);
  const [showWelcomeNotice, setShowWelcomeNotice] = useState<boolean>(shouldShowInitialNotice);

  useEffect(() => {
    const onPopState = () => setRoute(parseRoute(window.location.pathname));
    window.addEventListener('popstate', onPopState);
    return () => window.removeEventListener('popstate', onPopState);
  }, []);

  const navigate = (path: string) => {
    window.history.pushState({}, '', path);
    setRoute(parseRoute(path));
    window.scrollTo({ top: 0, behavior: 'smooth' });
  };

  const handleCloseNotice = (dontShowAgain: boolean) => {
    try {
      if (dontShowAgain) {
        window.localStorage.setItem(RUMO_NOTICE_STORAGE_KEY, '1');
      } else {
        window.localStorage.removeItem(RUMO_NOTICE_STORAGE_KEY);
      }
    } catch {
      // Ignora restrições de armazenamento local
    }
    setShowWelcomeNotice(false);
  };

  const handleOpenNotice = () => setShowWelcomeNotice(true);

  // Garante regra de acesso: /dashboard só abre após um arquivo ser tratado naquela FIR.
  useEffect(() => {
    if (
      route.name === 'dashboard' &&
      (!activeResult || activeResult.info.fir !== route.fir || !activeResult.dashboard)
    ) {
      window.history.replaceState({}, '', `/cindacta/${route.fir.toLowerCase()}`);
      setRoute({ name: 'cindacta', fir: route.fir });
    }
  }, [route, activeResult]);

  let content: React.ReactNode = null;

  if (route.name === 'wiki') {
    content = (
      <WikiPage onNavigateHome={() => navigate('/')} onOpenNotice={handleOpenNotice} />
    );
  } else if (route.name === 'dashboard') {
    if (activeResult && activeResult.info.fir === route.fir && activeResult.dashboard) {
      content = (
        <DashboardPage
          fir={route.fir}
          dashboard={activeResult.dashboard}
          onBackToResult={() => navigate(`/cindacta/${route.fir.toLowerCase()}`)}
          onProcessAnother={() => {
            setActiveResult(null);
            navigate(`/cindacta/${route.fir.toLowerCase()}`);
          }}
          onNavigateHome={() => {
            setActiveResult(null);
            navigate('/');
          }}
          onOpenWiki={() => navigate('/wiki')}
          onOpenNotice={handleOpenNotice}
        />
      );
    }
  } else if (route.name === 'rules') {
    const firResult = activeResult && activeResult.info.fir === route.fir ? activeResult : null;
    content = (
      <RulesPage
        fir={route.fir}
        activeJobId={firResult?.jobId}
        activeRplName={firResult?.rplName}
        onBackToTreatment={() => navigate(`/cindacta/${route.fir.toLowerCase()}`)}
        onNavigateHome={() => {
          setActiveResult(null);
          navigate('/');
        }}
        onOpenWiki={() => navigate('/wiki')}
        onOpenNotice={handleOpenNotice}
      />
    );
  } else if (route.name === 'cindacta') {
    const firResult = activeResult && activeResult.info.fir === route.fir ? activeResult : null;
    content = (
      <CindactaPage
        fir={route.fir}
        result={firResult}
        onResultChange={(res) => setActiveResult(res)}
        onOpenDashboard={(fir) => navigate(`/cindacta/${fir.toLowerCase()}/dashboard`)}
        onOpenRules={(fir) => navigate(`/cindacta/${fir.toLowerCase()}/rules`)}
        onNavigateHome={() => {
          setActiveResult(null);
          navigate('/');
        }}
        onOpenWiki={() => navigate('/wiki')}
        onOpenNotice={handleOpenNotice}
      />
    );
  } else {
    content = (
      <HomePage
        onSelectCindacta={(fir) => {
          setActiveResult(null);
          navigate(`/cindacta/${fir.toLowerCase()}`);
        }}
        onOpenWiki={() => navigate('/wiki')}
        onOpenNotice={handleOpenNotice}
      />
    );
  }

  return (
    <>
      {content}
      <WelcomeNoticeModal isOpen={showWelcomeNotice} onClose={handleCloseNotice} />
    </>
  );
};
