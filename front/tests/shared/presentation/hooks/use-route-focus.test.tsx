import { render } from '@testing-library/react';
import { describe, expect, it } from 'vitest';
import { useRouteFocus } from '@/shared/presentation/hooks/use-route-focus';
import { navigationState } from '../../../support/navigation';

function Page() {
  useRouteFocus();
  return (
    <main>
      <h1>Título</h1>
      <button>Algo</button>
    </main>
  );
}

describe('useRouteFocus', () => {
  it('does not steal focus on the first render', () => {
    render(<Page />);
    expect(document.body).toHaveFocus();
  });
  it('focuses the h1 after the route changes', () => {
    const { rerender, getByRole } = render(<Page />);
    navigationState.pathname = '/other';
    rerender(<Page />);
    expect(getByRole('heading', { level: 1 })).toHaveFocus();
  });
});
