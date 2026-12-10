import { buttonVariants } from '@heroui/react';
import Link from 'next/link';
import type { ComponentProps } from 'react';

type Variant = 'primary' | 'secondary' | 'tertiary' | 'danger';

/** A navigation link that looks like a HeroUI button (a link, not a button: it changes the page). */
export function LinkButton({
  variant = 'primary',
  className,
  ...props
}: ComponentProps<typeof Link> & { variant?: Variant }) {
  return (
    <Link
      {...props}
      className={`${buttonVariants({ variant })} inline-flex min-h-11 items-center justify-center ${className ?? ''}`}
    />
  );
}
