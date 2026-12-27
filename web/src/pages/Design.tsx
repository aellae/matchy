import { useState } from 'react'
import { Button } from '../components/Button'
import { Card } from '../components/Card'
import { Choices } from '../components/Choices'
import { Field } from '../components/Field'
import { Layout } from '../components/Layout'
import { Notice } from '../components/Notice'
import { TextArea } from '../components/TextArea'
import { Logo, Ticks } from '../mochi/marks'
import { Loading, Mochi, Portrait, portraits, poses } from '../mochi/Mochi'
import { Story } from '../mochi/Story'

/** Every part of the design system on one page. Exists only during development. */
export default function Design() {
  const [play, setPlay] = useState({ direction: 'forwards' as 'forwards' | 'backwards', run: 0 })
  const start = (direction: 'forwards' | 'backwards') => setPlay(({ run }) => ({ direction, run: run + 1 }))
  return (
    <Layout>
      <h1 className="text-4xl">Design system</h1>
      <Card>
        <h2 className="text-2xl">Story</h2>
        <Story key={play.run} direction={play.direction} />
        <div className="flex flex-wrap gap-3">
          <Button onClick={() => start('forwards')}>It’s a match</Button>
          <Button look="quiet" onClick={() => start('backwards')}>
            Match ended
          </Button>
        </div>
      </Card>
      <Card>
        <h2 className="text-2xl">Mochi</h2>
        {(['you', 'them'] as const).map((who) => (
          <div key={who} className="grid grid-cols-4 gap-2 sm:grid-cols-8">
            {poses.map((pose) => (
              <figure key={pose} className="text-center text-sm text-rice-dim">
                <Mochi who={who} pose={pose} className="w-full" />
                {pose}
              </figure>
            ))}
          </div>
        ))}
        <div className="flex flex-wrap items-center justify-around gap-6">
          <Logo className="h-28" />
          <Loading />
          <p>
            <Ticks who="them" /> 3 new messages <Ticks who="you" />
          </p>
        </div>
      </Card>
      <Card>
        <h2 className="text-2xl">Portraits</h2>
        <div className="grid grid-cols-5 gap-2 sm:grid-cols-10">
          {portraits.map((name) => (
            <figure key={name} className="text-center text-sm text-rice-dim">
              <Portrait name={name} className="w-full" />
              {name}
            </figure>
          ))}
        </div>
      </Card>
      <Card>
        <h2 className="text-2xl">Buttons</h2>
        <div className="flex flex-wrap gap-3">
          <Button>Save</Button>
          <Button look="squish">Squish</Button>
          <Button look="quiet">Cancel</Button>
          <Button look="danger">Block</Button>
          <Button busy>Saving…</Button>
        </div>
      </Card>
      <Card>
        <h2 className="text-2xl">Forms</h2>
        <Notice kind="good">Your profile is saved.</Notice>
        <Notice kind="problem">Some fields need another look.</Notice>
        <Field label="First name" placeholder="Momo" />
        <Field label="Email" type="email" hint="Only you can see it." error="This doesn’t look like an email address." />
        <Choices
          legend="I want to meet"
          name="seeks"
          type="checkbox"
          options={[
            { value: 'women', label: 'Women' },
            { value: 'men', label: 'Men' },
          ]}
          chosen={['women']}
        />
        <TextArea label="About me" name="bio" hint="What makes you smile?" defaultValue="Mochi." maxLength={500} />
      </Card>
    </Layout>
  )
}
