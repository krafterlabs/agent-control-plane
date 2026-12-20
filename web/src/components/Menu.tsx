import * as DM from "@radix-ui/react-dropdown-menu";
import { Icon, type IconName } from "@/components/icons";

export type MenuOption = { value: string; label: string; count?: number };

export function RadioMenu({
  label,
  value,
  display,
  options,
  onChange,
  icon,
}: {
  label: string;
  value: string;
  display: string;
  options: MenuOption[];
  onChange: (value: string) => void;
  icon?: IconName;
}) {
  return (
    <DM.Root>
      <DM.Trigger asChild>
        {icon ? (
          <button type="button" className="navitem mbtn" aria-label={`${label}: ${display}`} title={`${label}: ${display}`}>
            <span className="ico"><Icon name={icon} /></span>
            <span className="label">{label} <b>{display}</b></span>
            <span className="caret"><Icon name="chev" /></span>
          </button>
        ) : (
          <button type="button" className="btn" aria-label={`${label}: ${display}`}>
            <span className="muted">{label}</span> {display} <Icon name="chev" className="caret" />
          </button>
        )}
      </DM.Trigger>
      <DM.Portal>
        <DM.Content className="menu" align="start" side={icon ? "top" : "bottom"} sideOffset={4} collisionPadding={8}>
          <DM.RadioGroup value={value} onValueChange={onChange}>
            {options.map((o) => (
              <DM.RadioItem key={o.value} value={o.value} className="menuitem" role="menuitemradio" aria-checked={o.value === value}>
                <span style={{ flex: 1 }}>{o.label}</span>
                {o.count !== undefined ? <span className="muted">{o.count}</span> : null}
              </DM.RadioItem>
            ))}
          </DM.RadioGroup>
        </DM.Content>
      </DM.Portal>
    </DM.Root>
  );
}
