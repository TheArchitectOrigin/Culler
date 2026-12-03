# Changelog

This file holds one section for each Culler version, from the newest version to the oldest version.
The release workflow copies the section of a new version into the description of its GitHub release.
The [installation guide](INSTALL.md#versions) gives the version rules.

## 0.1.2

### Changes

- **Setup with Docker Desktop file sharing.** Setup stopped with the message `host attachment canary object has the wrong type, mode, or size` when Docker Desktop file sharing kept the owner write permission on a file from an agent container. Setup now accepts that file.
- **Restore after a failed update.** When `culler update` fails before commit, Culler restores the previous release with the saved data from before the update, then reports the cause. If that restore fails, work stays stopped, and `culler update` retries the update or restores the previous release.
- **Update start.** `culler update` does not start while the services or the command run a release other than the last verified release, because a failed update can restore only that release. Culler stays unchanged.
- **Update checkpoint.** An update stopped at its checkpoint when a Project tool home held symbolic links. The checkpoint now accepts its copy of those links.

### Known limits

- Culler is in early access. A 0.x minor version can change the public interface.
- Culler supports one operator on one Mac with Apple silicon, and it requires Docker Desktop.
- Agent containers have open internet access. They can reach services on the loopback address of your Mac. Culler's own services require a token or a secret path.

### Database compatibility

The database schema is the same as in 0.1.1.
An update from 0.1.0 or 0.1.1 keeps the database.

### Update effects

- `culler update` stops Culler and interrupts active runs. Interrupted work can require a retry.
- The update keeps the configuration, the credentials, the database, and the Project repositories and worktrees.

## 0.1.1

### Changes

- **Agent profile deletion.** The dashboard and Collie can delete an agent profile that no role uses. Deletion keeps the connection and the other agent profiles that use it.
- **Clear failures.** A Project infrastructure notice with one or two counted failures offers **Clear failures**. The action resets the failure count and the retry time of that Project.
- **Dismiss.** The notice of a failed Collie reply offers **Dismiss**. The reply stays in the conversation and keeps **Retry reply**.
- **Provider account allowance.** When a provider account has no available allowance, the connection notice shows the provider's reset time, and Culler retries at that time. **Retry connection** retries sooner.
- **License.** Culler has the MIT license.

### Known limits

- Culler is in early access. A 0.x minor version can change the public interface.
- Culler supports one operator on one Mac with Apple silicon, and it requires Docker Desktop.
- Agent containers have open internet access. They can reach services on the loopback address of your Mac. Culler's own services require a token or a secret path.

### Database compatibility

The database schema is the same as in 0.1.0.
An update from 0.1.0 keeps the database.

### Update effects

- `culler update` stops Culler and interrupts active runs. Interrupted work can require a retry.
- The update keeps the configuration, the credentials, the database, and the Project repositories and worktrees.

## 0.1.0

### Features

Culler 0.1.0 is the first public release.
Culler is a software factory that runs on your own Mac.
Its agents work toward your vision, on your repositories, through any AI provider.
You own the factory, the code, and the final say.

- **The factory line.** Five roles take each task to you. The Strategist proposes high-leverage tasks toward the `VISION.md` of the Project. The Arbiter promotes one proposal. The Worker submits one commit. The Verifier checks the commit against the acceptance criteria. The Packager writes the review packet.
- **Review packets.** You approve each task from its review packet before its commit reaches the `culler` branch of the Project.
- **Collie.** Collie is your Culler assistant. Define new tasks with Collie in the dashboard or from Discord.
- **The dashboard.** The dashboard holds the Board, the review packets, Collie, and the configuration of Culler and each Project.
- **OpenWiki.** The Scribe maintains a wiki for each Project. Agents use it as an index of the repository, and you use it to follow the Project as it changes.
- **AgentsView.** AgentsView shows the trace of each agent session.
- **Prepared environments.** The setup agent prepares the dependencies of each new Project and reports each environment limit.
- **Harnesses.** Agents run in Claude Code, Codex, or OpenCode. OpenCode connects other AI providers.
- **Multiple Projects.** Different Projects run at the same time.
- **Sandboxed agents.** Each agent run starts in a new container in Docker Desktop. A provider proxy adds your credentials to each model request, so agent containers hold no provider credentials.
- **Discord.** Optional. Talk with Collie and get alerts about blocked tasks.
- **Install and updates.** One script installs Culler and guides the setup. `culler update` installs a new release and keeps your data. An interrupted update can retry the same release or restore the previous release.

### Known limits

- Culler is in early access. A 0.x minor version can change the public interface.
- Culler supports one operator on one Mac with Apple silicon, and it requires Docker Desktop.
- Agent containers have open internet access. They can reach services on the loopback address of your Mac. Culler's own services require a token or a secret path.
