'use client';

import { createContext, useContext, type ReactNode } from 'react';
import { createContainer, type Container } from './container';

const ContainerContext = createContext<Container | null>(null);
let defaultContainer: Container | null = null;

export function ContainerProvider({
  container,
  children,
}: {
  container: Container;
  children: ReactNode;
}) {
  return <ContainerContext value={container}>{children}</ContainerContext>;
}

export function useContainer(): Container {
  const provided = useContext(ContainerContext);
  if (provided) return provided;
  defaultContainer ??= createContainer();
  return defaultContainer;
}
