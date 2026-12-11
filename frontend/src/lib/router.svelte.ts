class RouterState {
  path = $state(typeof window !== 'undefined' ? window.location.pathname : '/');
  search = $state(typeof window !== 'undefined' ? window.location.search : '');

  constructor() {
    if (typeof window !== 'undefined') {
      window.addEventListener('popstate', () => {
        this.path = window.location.pathname;
        this.search = window.location.search;
      });
    }
  }
}

export const router = new RouterState();

export function navigate(to: string, replace = false) {
  if (typeof window === 'undefined') return;
  const target = new URL(to, window.location.origin);
  if (target.pathname === window.location.pathname && target.search === window.location.search) {
    if (target.hash) {
      document.querySelector(target.hash)?.scrollIntoView({ behavior: 'smooth' });
    }
    return;
  }
  if (replace) {
    window.history.replaceState({}, '', target.pathname + target.search + target.hash);
  } else {
    window.history.pushState({}, '', target.pathname + target.search + target.hash);
  }
  router.path = target.pathname;
  router.search = target.search;
  if (!target.hash) {
    window.scrollTo({ top: 0 });
  } else {
    setTimeout(() => document.querySelector(target.hash)?.scrollIntoView({ behavior: 'smooth' }), 30);
  }
}
