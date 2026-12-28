import { useState } from 'react'
import { genders, saveDetails } from '../../api/profile'
import { Button } from '../../components/Button'
import { Card } from '../../components/Card'
import { Choices } from '../../components/Choices'
import { Notice } from '../../components/Notice'
import { TextArea } from '../../components/TextArea'
import { useForm } from '../../forms/useForm'
import type { FormCardProps } from './ProfilePage'
import { TagInput } from './TagInput'
import { t } from '../../i18n/t'

const labels = { woman: t('Woman'), man: t('Man'), 'non-binary': t('Non-binary') }
const plurals = { woman: t('Women'), man: t('Men'), 'non-binary': t('Non-binary people') }

export function AboutCard({ profile, onChange, onEdited }: FormCardProps) {
  const [tags, setTags] = useState(profile.tags)
  const [saved, setSaved] = useState(false)
  const [saves, setSaves] = useState(0)
  const edited = () => {
    setSaved(false)
    onEdited('about', true)
  }
  const { busy, error, fields, onSubmit } = useForm(async (values, form) => {
    setSaved(false)
    const seeks = form.getAll('seeks').map(String)
    // A tag still in the input counts too: forgetting Enter shouldn't lose it.
    const all = values.newTag?.trim() ? [...tags, values.newTag] : tags
    const profile = await saveDetails({ gender: values.gender ?? '', seeks, bio: values.bio ?? '', tags: all })
    onEdited('about', false)
    onChange(profile)
    setTags(profile.tags)
    setSaves((count) => count + 1)
    setSaved(true)
  })
  return (
    <Card>
      <h2 className="text-2xl">{t('About you')}</h2>
      <form onSubmit={onSubmit} onChange={edited} className="flex flex-col gap-6">
        <Choices
          legend={t('I am a')}
          name="gender"
          type="radio"
          options={genders.map((value) => ({ value, label: labels[value] }))}
          chosen={[profile.gender]}
          error={fields.gender}
        />
        <Choices
          legend={t('I want to meet')}
          hint={t('Leave this empty to meet everyone.')}
          name="seeks"
          type="checkbox"
          options={genders.map((value) => ({ value, label: plurals[value] }))}
          chosen={profile.seeks}
          error={fields.seeks}
        />
        <TextArea
          label={t('About me')}
          name="bio"
          hint={t('What makes you smile?')}
          defaultValue={profile.bio}
          maxLength={500}
          error={fields.bio}
        />
        <TagInput
          key={saves}
          tags={tags}
          error={fields.tags}
          onChange={(next) => {
            setTags(next)
            edited()
          }}
        />
        {error && <Notice kind="problem">{error.message}</Notice>}
        {saved && <Notice kind="good">{t('Saved.')}</Notice>}
        <Button type="submit" busy={busy} className="self-start">
          {busy ? t('Saving…') : t('Save')}
        </Button>
      </form>
    </Card>
  )
}
