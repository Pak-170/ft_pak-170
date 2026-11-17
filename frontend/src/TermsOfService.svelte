<script lang="ts">
  const lastUpdated = 'December 4, 2026';
</script>

<svelte:head>
  <title>Terms of Service | PAK-170</title>
  <meta
    name="description"
    content="Read the terms and conditions for using the PAK-170 application."
  />
</svelte:head>

<div class="legal-page">
  <header>
    <span class="section-label">PAK SYSTEMS // LEGAL</span>
    <h1>TERMS OF SERVICE</h1>
    <p>Last updated: {lastUpdated}</p>
  </header>

  <main>
    <section>
      <h2>1. Introduction</h2>
      <p>
        Welcome to PAK-170. These Terms of Service describe the conditions for
        accessing and using the PAK-170 application.
      </p>
      <p>
        PAK-170 is an educational software project developed for academic
        purposes. It provides user accounts, profiles and real-time
        communication through private and group chats.
      </p>
      <p>
        By accessing or using the application, users agree to follow these
        terms.
      </p>
    </section>

    <section>
      <h2>2. Eligibility and Accounts</h2>
      <p>
        Users must provide accurate information when creating an account. Each
        user is responsible for maintaining the confidentiality of their login
        credentials.
      </p>
      <ul>
        <li>Do not share your password with other users.</li>
        <li>Do not impersonate another person.</li>
        <li>
          Do not create accounts using misleading or fraudulent information.
        </li>
        <li>
          Notify the project administrator if you suspect unauthorised access.
        </li>
      </ul>
    </section>

    <section>
      <h2>3. Acceptable Use</h2>
      <p>
        Users agree to use PAK-170 responsibly and in accordance with applicable
        laws.
      </p>
      <p>The following activities are prohibited:</p>
      <ul>
        <li>Harassment, threats, bullying or abusive behaviour.</li>
        <li>Sharing illegal, harmful or deliberately malicious content.</li>
        <li>
          Attempting to access another user's account or private information.
        </li>
        <li>
          Disrupting, damaging or interfering with the application's operation.
        </li>
        <li>
          Using the application to distribute spam or unsolicited content.
        </li>
        <li>
          Attempting to exploit vulnerabilities or bypass security controls
          without authorisation.
        </li>
      </ul>
    </section>

    <section>
      <h2>4. Communication and User Content</h2>
      <p>
        Users are responsible for the messages and other content they submit
        through the application.
      </p>
      <p>
        Messages sent in private chats are intended for the participants of
        those conversations. Messages sent in group chats may be visible to all
        members of the respective group.
      </p>
      <p>
        Users must respect the privacy and rights of other participants. Do not
        share another person's private information without appropriate
        authorisation.
      </p>
    </section>

    <section>
      <h2>5. Intellectual Property</h2>
      <p>
        The PAK-170 application, including its original design, interface and
        software components, is part of an educational project.
      </p>
      <p>
        Users retain responsibility for ensuring that content they submit does
        not violate the intellectual property rights of others.
      </p>
      <p>
        No ownership of the application's intellectual property is transferred
        to users through their use of the service.
      </p>
    </section>

    <section>
      <h2>6. Availability and Modifications</h2>
      <p>
        PAK-170 is an academic project and may be modified, interrupted or
        discontinued as part of its development, testing or evaluation.
      </p>
      <p>
        Features may change or become temporarily unavailable without prior
        notice. Continuous availability is not guaranteed.
      </p>
    </section>

    <section>
      <h2>7. Account Suspension and Termination</h2>
      <p>
        Access to the application may be restricted or suspended when necessary
        to protect the system, its users or the integrity of the project.
      </p>
      <p>
        Users may request account termination by contacting the project
        administrator. Requests concerning the deletion of personal information
        will be handled in accordance with applicable data protection
        legislation.
      </p>
    </section>

    <section>
      <h2>8. Security</h2>
      <p>
        Users must not attempt to compromise the security of PAK-170 or
        interfere with other users' accounts and communications.
      </p>
      <p>
        Security testing must only be performed with explicit authorisation from
        the project owner.
      </p>
    </section>

    <section>
      <h2>9. Disclaimer</h2>
      <p>
        PAK-170 is provided as an educational project and is not intended to be
        used as a production communication platform.
      </p>
      <p>
        The application may contain bugs, errors or incomplete features. Users
        should not rely on it for critical communications or the storage of
        important information.
      </p>
    </section>

    <section>
      <h2>10. Privacy</h2>
      <p>
        The collection and processing of personal information is described in
        our
        <a href="#/privacy">Privacy Policy</a>.
      </p>
      <p>
        By using the application, users acknowledge that they have been provided
        access to that policy.
      </p>
    </section>

    <section>
      <h2>11. Changes to These Terms</h2>
      <p>
        These Terms of Service may be updated when the project evolves. Any
        revised version will be published on this page with an updated revision
        date.
      </p>
      <p>Users are encouraged to review this page periodically.</p>
    </section>

    <section>
      <h2>12. Contact</h2>
      <p>For questions regarding these Terms of Service, contact:</p>
      <p><strong>[CONTACT EMAIL]</strong></p>
    </section>
  </main>

  <footer>
    <a href="#/">RETURN TO PAK-170</a>
    <span>PAK-170 // TERMS</span>
  </footer>
</div>

<style>
  .legal-page {
    width: 100%;
    height: 100%;
    overflow-y: auto;
    padding: 24px;
    color: var(--green);
    background: var(--surface);
    font-family: 'VT323', monospace;
    box-sizing: border-box;
  }

  header {
    border-bottom: 1px solid var(--terminal-border);
    padding-bottom: 20px;
    margin-bottom: 24px;
  }

  .section-label,
  header p,
  footer {
    color: var(--green-dim);
  }

  h1,
  h2 {
    color: var(--green-bright);
    font-family: 'Press Start 2P', monospace;
  }

  h1 {
    font-size: clamp(14px, 2vw, 20px);
    line-height: 1.7;
  }

  h2 {
    font-size: 11px;
    line-height: 1.8;
    margin-bottom: 12px;
  }

  p,
  li {
    font-size: 19px;
    line-height: 1.5;
  }

  section {
    margin-bottom: 28px;
  }

  ul {
    padding-left: 24px;
  }

  a {
    color: var(--green-bright);
    text-decoration: underline;
  }

  a:focus-visible {
    outline: 2px solid var(--green-bright);
    outline-offset: 4px;
  }

  footer {
    display: flex;
    justify-content: space-between;
    flex-wrap: wrap;
    gap: 12px;
    border-top: 1px solid var(--terminal-border);
    padding-top: 18px;
  }

  @media (max-width: 600px) {
    .legal-page {
      padding: 16px;
    }

    footer {
      flex-direction: column;
    }
  }
</style>
