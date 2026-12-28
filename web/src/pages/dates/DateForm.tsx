import { useId, useState, type ComponentPropsWithoutRef } from 'react'
import type { Plan, Proposal } from '../../api/dates'
import { Button } from '../../components/Button'
import { Field } from '../../components/Field'
import { Notice } from '../../components/Notice'
import { useForm } from '../../forms/useForm'
import { clock, myZone, zoneName, zones } from './time'
import { t } from '../../i18n/t'

type Props = {
  who: { username: string; firstName: string }[]
  /** The person to start with. */
  first?: string
  /** The date to change, or none for a new one. */
  plan?: Plan
  onSend: (username: string, proposal: Proposal) => Promise<void>
  onClose: () => void
}

export function DateForm({ who, first, plan, onSend, onClose }: Props) {
  const zone = plan?.zone ?? myZone()
  // Read once: the page is not a clock.
  const [now] = useState(() => new Date().toISOString())
  const { busy, error, fields, onSubmit } = useForm((values) =>
    onSend(plan?.username ?? values.who ?? '', { place: values.place ?? '', at: values.at ?? '', zone: values.zone ?? '' }),
  )
  return (
    <form onSubmit={(event) => void onSubmit(event)} className="flex flex-col gap-5">
      {error && Object.keys(error.fields).length === 0 && <Notice kind="problem">{error.message}</Notice>}
      {!plan && (
        <Select label={t('With')} name="who" defaultValue={first}>
          {who.map(({ username, firstName }) => (
            <option key={username} value={username}>
              {firstName} ({username})
            </option>
          ))}
        </Select>
      )}
      <Field
        label={t('Place')}
        name="place"
        hint={t('Somewhere public is best for a first date.')}
        required
        maxLength={120}
        defaultValue={plan?.place}
        error={fields.place}
      />
      <Field
        label={t('Day and time')}
        name="at"
        type="datetime-local"
        required
        min={clock(now, zone)}
        defaultValue={plan && clock(plan.startsAt, plan.zone)}
        error={fields.at}
      />
      <Select label={t('Time zone of the place')} name="zone" defaultValue={zone} error={fields.zone}>
        {zones(zone).map((name) => (
          <option key={name} value={name}>
            {zoneName(name)}
          </option>
        ))}
      </Select>
      {plan?.status === 'accepted' && <p className="text-rice-dim">{t('{name} will have to say yes again.', { name: plan.firstName })}</p>}
      <div className="flex flex-wrap gap-3">
        <Button type="submit" busy={busy}>
          {plan ? t('Propose the change') : t('Ask them out')}
        </Button>
        <Button look="quiet" onClick={onClose}>
          {t('Never mind')}
        </Button>
      </div>
    </form>
  )
}

type SelectProps = ComponentPropsWithoutRef<'select'> & { label: string; error?: string }

function Select({ label, error, ...rest }: SelectProps) {
  const id = useId()
  return (
    <div className="flex flex-col gap-1.5">
      <label htmlFor={id} className="font-bold">
        {label}
      </label>
      <select
        id={id}
        className="min-h-12 w-full rounded-2xl border-2 border-rice-dim bg-night-raised px-4 text-base"
        {...rest}
      />
      {error && <p className="font-bold text-sakura-line">! {error}</p>}
    </div>
  )
}
