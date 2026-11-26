import {
  Box,
  Button,
  CloseButton,
  Container,
  Drawer,
  Flex,
  HStack,
  IconButton,
  Menu,
  Portal,
  Spacer,
  Stack,
  Text,
} from '@chakra-ui/react';
import {
  Bot,
  CircleUserRound,
  Hash,
  LogOut,
  Menu as MenuIcon,
  Settings,
  Users,
  type LucideIcon,
} from 'lucide-react';
import { useState } from 'react';
import { Outlet, Link as RouterLink, useLocation } from 'react-router';
import { BrandMark } from '../../components/BrandMark';
import { ColorModeButton } from '../../components/ui/ColorModeButton';
import { displayNameOf, isAdmin, type User } from '../../domain/user';
import { useCurrentUser } from '../session/currentUser';
import { useLogout } from '../session/sessionMutations';

interface NavItem {
  to: string;
  label: string;
  icon: LucideIcon;
  adminOnly: boolean;
  /** Reports whether the item names the page at `pathname`. */
  matches: (pathname: string) => boolean;
}

const NAV_ITEMS: readonly NavItem[] = [
  {
    to: '/',
    label: 'Agents',
    icon: Bot,
    adminOnly: false,
    matches: (pathname) => pathname === '/' || pathname.startsWith('/agents/'),
  },
  {
    to: '/channels',
    label: 'Channels',
    icon: Hash,
    adminOnly: false,
    matches: (pathname) => pathname.startsWith('/channels'),
  },
  {
    to: '/users',
    label: 'Users',
    icon: Users,
    adminOnly: true,
    matches: (pathname) => pathname.startsWith('/users'),
  },
  {
    to: '/settings',
    label: 'Settings',
    icon: Settings,
    adminOnly: false,
    matches: (pathname) => pathname.startsWith('/settings'),
  },
];

interface NavLinksProps {
  items: readonly NavItem[];
  pathname: string;
  onNavigate?: () => void;
}

function NavLinks({ items, pathname, onNavigate }: NavLinksProps) {
  return items.map((item) => {
    const active = item.matches(pathname);
    const ItemIcon = item.icon;
    return (
      <Button
        key={item.to}
        asChild
        size="sm"
        variant={active ? 'subtle' : 'ghost'}
        justifyContent="flex-start"
      >
        <RouterLink
          to={item.to}
          aria-current={active ? 'page' : undefined}
          onClick={onNavigate}
        >
          <ItemIcon />
          {item.label}
        </RouterLink>
      </Button>
    );
  });
}

interface UserMenuProps {
  user: User;
}

function UserMenu({ user }: UserMenuProps) {
  const logout = useLogout();
  return (
    <Menu.Root positioning={{ placement: 'bottom-end' }}>
      <Menu.Trigger asChild>
        <Button variant="ghost" size="sm" aria-label="Account menu">
          <CircleUserRound />
          <Text as="span" display={{ base: 'none', sm: 'inline' }}>
            {displayNameOf(user)}
          </Text>
        </Button>
      </Menu.Trigger>
      <Portal>
        <Menu.Positioner>
          <Menu.Content minW="56">
            <Box px="2" py="1.5">
              <Text fontWeight="medium">{displayNameOf(user)}</Text>
              <Text color="fg.muted" textStyle="xs">
                {user.username} · {user.role}
              </Text>
            </Box>
            <Menu.Separator />
            <Menu.Item value="settings" asChild>
              <RouterLink to="/settings">
                <Settings />
                Settings
              </RouterLink>
            </Menu.Item>
            <Menu.Item
              value="logout"
              onSelect={() => {
                logout.mutate();
              }}
            >
              <LogOut />
              Sign out
            </Menu.Item>
          </Menu.Content>
        </Menu.Positioner>
      </Portal>
    </Menu.Root>
  );
}

/** The frame around every signed-in page: header, navigation, and content. */
export function AppLayout() {
  const user = useCurrentUser();
  const { pathname } = useLocation();
  const [drawerOpen, setDrawerOpen] = useState(false);
  const items = NAV_ITEMS.filter((item) => !item.adminOnly || isAdmin(user));

  return (
    <Box minH="100dvh" bg="bg.subtle">
      <Flex
        as="header"
        position="sticky"
        top="0"
        zIndex="sticky"
        h="14"
        px={{ base: '3', md: '6' }}
        align="center"
        gap="2"
        bg="bg"
        borderBottomWidth="1px"
      >
        <IconButton
          display={{ base: 'inline-flex', md: 'none' }}
          aria-label="Open navigation"
          variant="ghost"
          size="sm"
          onClick={() => {
            setDrawerOpen(true);
          }}
        >
          <MenuIcon />
        </IconButton>
        <RouterLink to="/" aria-label="AgentGrid home">
          <BrandMark />
        </RouterLink>
        <HStack
          as="nav"
          aria-label="Main"
          display={{ base: 'none', md: 'flex' }}
          ml="6"
          gap="1"
        >
          <NavLinks items={items} pathname={pathname} />
        </HStack>
        <Spacer />
        <ColorModeButton />
        <UserMenu user={user} />
      </Flex>

      <Drawer.Root
        open={drawerOpen}
        placement="start"
        size="xs"
        onOpenChange={(details) => {
          setDrawerOpen(details.open);
        }}
      >
        <Portal>
          <Drawer.Backdrop />
          <Drawer.Positioner>
            <Drawer.Content>
              <Drawer.Header>
                <Drawer.Title>
                  <BrandMark />
                </Drawer.Title>
              </Drawer.Header>
              <Drawer.Body>
                <Stack as="nav" aria-label="Main" gap="1">
                  <NavLinks
                    items={items}
                    pathname={pathname}
                    onNavigate={() => {
                      setDrawerOpen(false);
                    }}
                  />
                </Stack>
              </Drawer.Body>
              <Drawer.CloseTrigger asChild>
                <CloseButton size="sm" />
              </Drawer.CloseTrigger>
            </Drawer.Content>
          </Drawer.Positioner>
        </Portal>
      </Drawer.Root>

      <Container
        as="main"
        maxW="6xl"
        px={{ base: '4', md: '6' }}
        py={{ base: '5', md: '8' }}
      >
        <Outlet />
      </Container>
    </Box>
  );
}
