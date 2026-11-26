import {
  Button,
  Flex,
  Group,
  Input,
  InputGroup,
  Switch,
} from '@chakra-ui/react';
import { Search } from 'lucide-react';
import type { AgentFilter, PresenceFilter } from '../../domain/agent';

const PRESENCE_OPTIONS: ReadonlyArray<{
  value: PresenceFilter;
  label: string;
}> = [
  { value: 'all', label: 'All' },
  { value: 'online', label: 'Online' },
  { value: 'offline', label: 'Offline' },
];

interface AgentFilterBarProps {
  filter: AgentFilter;
  onChange: (filter: AgentFilter) => void;
}

/** The search box and filters above the agent list. */
export function AgentFilterBar({ filter, onChange }: AgentFilterBarProps) {
  return (
    <Flex gap="3" wrap="wrap" align="center" mb="4">
      <InputGroup startElement={<Search size={16} />} flex="1" minW="56">
        <Input
          type="search"
          placeholder="Search name, owner, or description"
          aria-label="Search agents"
          value={filter.text}
          onChange={(e) => {
            onChange({ ...filter, text: e.target.value });
          }}
        />
      </InputGroup>
      <Group attached role="group" aria-label="Connection status">
        {PRESENCE_OPTIONS.map((option) => (
          <Button
            key={option.value}
            size="sm"
            variant={filter.presence === option.value ? 'solid' : 'outline'}
            aria-pressed={filter.presence === option.value}
            onClick={() => {
              onChange({ ...filter, presence: option.value });
            }}
          >
            {option.label}
          </Button>
        ))}
      </Group>
      <Switch.Root
        checked={filter.mineOnly}
        onCheckedChange={(details) => {
          onChange({ ...filter, mineOnly: details.checked });
        }}
      >
        <Switch.HiddenInput />
        <Switch.Control />
        <Switch.Label>Mine only</Switch.Label>
      </Switch.Root>
    </Flex>
  );
}
