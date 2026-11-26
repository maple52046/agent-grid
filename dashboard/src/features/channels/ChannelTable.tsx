import { Flex, Link, Stack, Table, Text } from '@chakra-ui/react';
import { Link as RouterLink, useNavigate } from 'react-router';
import { channelPath } from '../../components/paths';
import type { Channel } from '../../domain/channel';
import { ChannelBadges } from './ChannelBadges';

interface ChannelTableProps {
  channels: readonly Channel[];
}

/** Lists channels in the order given; each row opens the channel's page. */
export function ChannelTable({ channels }: ChannelTableProps) {
  const navigate = useNavigate();
  return (
    <Table.ScrollArea borderWidth="1px" borderRadius="l2" bg="bg">
      <Table.Root size="sm" interactive>
        <Table.Header>
          <Table.Row>
            <Table.ColumnHeader>Channel</Table.ColumnHeader>
            <Table.ColumnHeader display={{ base: 'none', md: 'table-cell' }}>
              Owner
            </Table.ColumnHeader>
            <Table.ColumnHeader textAlign="end">Members</Table.ColumnHeader>
            <Table.ColumnHeader
              textAlign="end"
              display={{ base: 'none', sm: 'table-cell' }}
            >
              Online
            </Table.ColumnHeader>
          </Table.Row>
        </Table.Header>
        <Table.Body>
          {channels.map((channel) => (
            <Table.Row
              key={channel.id}
              cursor="pointer"
              onClick={() => {
                void navigate(channelPath(channel.name));
              }}
            >
              <Table.Cell maxW="md">
                <Stack gap="1">
                  <Flex gap="2" align="center" wrap="wrap">
                    <Link asChild fontWeight="medium" colorPalette="teal">
                      <RouterLink
                        to={channelPath(channel.name)}
                        onClick={(e) => {
                          e.stopPropagation();
                        }}
                      >
                        {channel.name}
                      </RouterLink>
                    </Link>
                    <ChannelBadges channel={channel} />
                  </Flex>
                  {channel.description !== '' && (
                    <Text color="fg.muted" textStyle="xs" lineClamp={2}>
                      {channel.description}
                    </Text>
                  )}
                </Stack>
              </Table.Cell>
              <Table.Cell display={{ base: 'none', md: 'table-cell' }}>
                {channel.ownerUsername ?? (
                  <Text as="span" color="fg.muted">
                    System
                  </Text>
                )}
              </Table.Cell>
              <Table.Cell textAlign="end">{channel.memberCount}</Table.Cell>
              <Table.Cell
                textAlign="end"
                display={{ base: 'none', sm: 'table-cell' }}
              >
                {channel.onlineCount}
              </Table.Cell>
            </Table.Row>
          ))}
        </Table.Body>
      </Table.Root>
    </Table.ScrollArea>
  );
}
