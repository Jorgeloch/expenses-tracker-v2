import type { SVGProps } from 'react';

export type IconComponent = (props: SVGProps<SVGSVGElement>) => React.JSX.Element | null;

function base(props: SVGProps<SVGSVGElement>) {
  return {
    width: 24,
    height: 24,
    viewBox: '0 0 24 24',
    fill: 'none',
    stroke: 'currentColor',
    strokeWidth: 2,
    strokeLinecap: 'round' as const,
    strokeLinejoin: 'round' as const,
    'aria-hidden': true,
    focusable: false,
    ...props,
  };
}

export const HomeIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <path d="M3 11l9-8 9 8" />
    <path d="M5 10v10h14V10" />
  </svg>
);
export const MoreIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <circle cx="5" cy="12" r="1" />
    <circle cx="12" cy="12" r="1" />
    <circle cx="19" cy="12" r="1" />
  </svg>
);
export const UserIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <circle cx="12" cy="8" r="4" />
    <path d="M4 21c0-4 4-6 8-6s8 2 8 6" />
  </svg>
);
export const EyeIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <path d="M2 12s4-7 10-7 10 7 10 7-4 7-10 7S2 12 2 12z" />
    <circle cx="12" cy="12" r="3" />
  </svg>
);
export const EyeOffIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <path d="M3 3l18 18" />
    <path d="M10.6 6.1A9.8 9.8 0 0112 6c6 0 10 6 10 6a17 17 0 01-3.2 3.8M6.6 6.6A17 17 0 002 12s4 7 10 7a9.7 9.7 0 004.4-1" />
    <path d="M9.9 9.9a3 3 0 004.2 4.2" />
  </svg>
);
export const CardIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <rect x="2" y="5" width="20" height="14" rx="2" />
    <path d="M2 10h20" />
    <path d="M6 15h4" />
  </svg>
);
export const ChevronRightIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <path d="M9 6l6 6-6 6" />
  </svg>
);
export const PencilIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <path d="M4 20h4L19 9l-4-4L4 16v4z" />
    <path d="M13.5 6.5l4 4" />
  </svg>
);
export const TrashIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <path d="M4 7h16" />
    <path d="M9 7V4h6v3" />
    <path d="M6 7l1 13h10l1-13" />
    <path d="M10 11v6M14 11v6" />
  </svg>
);
export const ChevronLeftIcon: IconComponent = (props) => (
  <svg {...base(props)}>
    <path d="M15 6l-6 6 6 6" />
  </svg>
);
