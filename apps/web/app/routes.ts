import { index, route, type RouteConfig } from '@react-router/dev/routes';

export default [
    index('routes/home.tsx'),
    route(':slug', 'routes/link.tsx'),
    route('*', 'routes/not-found.tsx'),
] satisfies RouteConfig;
