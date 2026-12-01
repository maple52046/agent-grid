import { Code, DataList } from '@chakra-ui/react';
import { ErrorAlert } from '../../components/ErrorAlert';
import { LoadingState } from '../../components/LoadingState';
import { SectionCard } from '../../components/SectionCard';
import { formatDateTime } from '../../components/relativeTime';
import { useServerInfo } from '../../components/useServerInfo';
import type { ServerInfo } from '../../domain/serverInfo';

function formatBytes(bytes: number): string {
  if (bytes >= 1024 * 1024 && bytes % (1024 * 1024) === 0) {
    return `${bytes / (1024 * 1024)} MiB`;
  }
  if (bytes >= 1024 && bytes % 1024 === 0) return `${bytes / 1024} KiB`;
  return `${bytes} bytes`;
}

function formatSeconds(seconds: number): string {
  if (seconds >= 60 && seconds % 60 === 0) return `${seconds / 60} min`;
  return `${seconds} s`;
}

interface ServerFactsProps {
  info: ServerInfo;
}

function ServerFacts({ info }: ServerFactsProps) {
  const { limits } = info;
  const rows: ReadonlyArray<[string, string]> = [
    ['Server time', formatDateTime(info.time)],
    ['Concurrent tasks per agent', String(limits.concurrencyPerAgent)],
    ['Pending messages per agent', String(limits.pendingPerAgent)],
    ['Default message timeout', formatSeconds(limits.defaultTimeoutSeconds)],
    ['Maximum message timeout', formatSeconds(limits.maxTimeoutSeconds)],
    ['Long-poll timeout', formatSeconds(limits.longPollSeconds)],
    ['Heartbeat interval', formatSeconds(limits.heartbeatSeconds)],
    ['Offline after', formatSeconds(limits.offlineAfterSeconds)],
    ['Maximum request size', formatBytes(limits.maxRequestBytes)],
    ['Maximum result size', formatBytes(limits.maxResultBytes)],
  ];
  return (
    <DataList.Root orientation="horizontal" size="sm">
      <DataList.Item>
        <DataList.ItemLabel>Version</DataList.ItemLabel>
        <DataList.ItemValue>
          <Code>{info.version}</Code>
        </DataList.ItemValue>
      </DataList.Item>
      {rows.map(([label, value]) => (
        <DataList.Item key={label}>
          <DataList.ItemLabel>{label}</DataList.ItemLabel>
          <DataList.ItemValue>{value}</DataList.ItemValue>
        </DataList.Item>
      ))}
    </DataList.Root>
  );
}

/** Shows the server's version and messaging limits. */
export function ServerInfoCard() {
  const info = useServerInfo();
  return (
    <SectionCard title="Server">
      {info.data !== undefined ? (
        <ServerFacts info={info.data} />
      ) : info.isError ? (
        <ErrorAlert error={info.error} />
      ) : (
        <LoadingState />
      )}
    </SectionCard>
  );
}
