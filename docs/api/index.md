# API Endpoint

* [/api/v1/access-grants/{id}/effective](access-grants-id-effective.md) - GET The Access grant as one site or node sees it, with the origin of every overridden field.
* [/api/v1/access-grants/{id}/references](access-grants-id-references.md) - GET What this Access grant uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/access-grants/{id}/used-by](access-grants-id-used-by.md) - GET List the objects that reference this Access grant.
* [/api/v1/access-grants/{id}/uses](access-grants-id-uses.md) - GET List the objects this Access grant references.
* [/api/v1/access-grants/{id}](access-grants-id.md) - DELETE Delete a Access grant; GET Read a Access grant; PUT Replace a Access grant.
* [/api/v1/access-grants](access-grants.md) - GET List Access grant objects; POST Create a Access grant.
* [/api/v1/access-policies/{id}/effective](access-policies-id-effective.md) - GET The Access policy as one site or node sees it, with the origin of every overridden field.
* [/api/v1/access-policies/{id}/references](access-policies-id-references.md) - GET What this Access policy uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/access-policies/{id}/used-by](access-policies-id-used-by.md) - GET List the objects that reference this Access policy.
* [/api/v1/access-policies/{id}/uses](access-policies-id-uses.md) - GET List the objects this Access policy references.
* [/api/v1/access-policies/{id}](access-policies-id.md) - DELETE Delete a Access policy; GET Read a Access policy; PUT Replace a Access policy.
* [/api/v1/access-policies/try](access-policies-try.md) - POST Runs an access policy's workflow, saved or not, for one person against the live model: which step passes, is skipped by its guard, is left for the person or an approver, or fails; changes nothing and makes no grant.
* [/api/v1/access-policies](access-policies.md) - GET List Access policy objects; POST Create a Access policy.
* [/api/v1/access-resources/{id}/effective](access-resources-id-effective.md) - GET The Access resource as one site or node sees it, with the origin of every overridden field.
* [/api/v1/access-resources/{id}/references](access-resources-id-references.md) - GET What this Access resource uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/access-resources/{id}/used-by](access-resources-id-used-by.md) - GET List the objects that reference this Access resource.
* [/api/v1/access-resources/{id}/uses](access-resources-id-uses.md) - GET List the objects this Access resource references.
* [/api/v1/access-resources/{id}](access-resources-id.md) - DELETE Delete a Access resource; GET Read a Access resource; PUT Replace a Access resource.
* [/api/v1/access-resources](access-resources.md) - GET List Access resource objects; POST Create a Access resource.
* [/api/v1/access-settings/{id}/effective](access-settings-id-effective.md) - GET The Access settings as one site or node sees it, with the origin of every overridden field.
* [/api/v1/access-settings/{id}/references](access-settings-id-references.md) - GET What this Access settings uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/access-settings/{id}/used-by](access-settings-id-used-by.md) - GET List the objects that reference this Access settings.
* [/api/v1/access-settings/{id}/uses](access-settings-id-uses.md) - GET List the objects this Access settings references.
* [/api/v1/access-settings/{id}](access-settings-id.md) - DELETE Delete a Access settings; GET Read a Access settings; PUT Replace a Access settings.
* [/api/v1/access-settings](access-settings.md) - GET List Access settings objects; POST Create a Access settings.
* [/api/v1/ai-endpoints/{id}/effective](ai-endpoints-id-effective.md) - GET The AI model endpoint as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ai-endpoints/{id}/references](ai-endpoints-id-references.md) - GET What this AI model endpoint uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ai-endpoints/{id}/used-by](ai-endpoints-id-used-by.md) - GET List the objects that reference this AI model endpoint.
* [/api/v1/ai-endpoints/{id}/uses](ai-endpoints-id-uses.md) - GET List the objects this AI model endpoint references.
* [/api/v1/ai-endpoints/{id}](ai-endpoints-id.md) - DELETE Delete a AI model endpoint; GET Read a AI model endpoint; PUT Replace a AI model endpoint.
* [/api/v1/ai-endpoints](ai-endpoints.md) - GET List AI model endpoint objects; POST Create a AI model endpoint.
* [/api/v1/aliases/{id}/effective](aliases-id-effective.md) - GET The Alias as one site or node sees it, with the origin of every overridden field.
* [/api/v1/aliases/{id}/references](aliases-id-references.md) - GET What this Alias uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/aliases/{id}/used-by](aliases-id-used-by.md) - GET List the objects that reference this Alias.
* [/api/v1/aliases/{id}/uses](aliases-id-uses.md) - GET List the objects this Alias references.
* [/api/v1/aliases/{id}](aliases-id.md) - DELETE Delete a Alias; GET Read a Alias; PUT Replace a Alias.
* [/api/v1/aliases](aliases.md) - GET List Alias objects; POST Create a Alias.
* [/api/v1/anomalies/{id}](anomalies-id.md) - GET One alert or anomaly with its chart, if the caller may view its area.
* [/api/v1/anomalies](anomalies.md) - GET Open and recent alerts and anomalies of the areas the caller may view, newest first.
* [/api/v1/api-tokens/{id}/effective](api-tokens-id-effective.md) - GET The API token as one site or node sees it, with the origin of every overridden field.
* [/api/v1/api-tokens/{id}/references](api-tokens-id-references.md) - GET What this API token uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/api-tokens/{id}/used-by](api-tokens-id-used-by.md) - GET List the objects that reference this API token.
* [/api/v1/api-tokens/{id}/uses](api-tokens-id-uses.md) - GET List the objects this API token references.
* [/api/v1/api-tokens/{id}](api-tokens-id.md) - DELETE Delete a API token; GET Read a API token; PUT Replace a API token.
* [/api/v1/api-tokens](api-tokens.md) - GET List API token objects; POST Create a API token.
* [/api/v1/app-rules/{id}/effective](app-rules-id-effective.md) - GET The Application rule as one site or node sees it, with the origin of every overridden field.
* [/api/v1/app-rules/{id}/references](app-rules-id-references.md) - GET What this Application rule uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/app-rules/{id}/used-by](app-rules-id-used-by.md) - GET List the objects that reference this Application rule.
* [/api/v1/app-rules/{id}/uses](app-rules-id-uses.md) - GET List the objects this Application rule references.
* [/api/v1/app-rules/{id}](app-rules-id.md) - DELETE Delete a Application rule; GET Read a Application rule; PUT Replace a Application rule.
* [/api/v1/app-rules](app-rules.md) - GET List Application rule objects; POST Create a Application rule.
* [/api/v1/apply/confirm](apply-confirm.md) - POST Keep the pending change.
* [/api/v1/apply/rollback](apply-rollback.md) - POST Take the pending change back now.
* [/api/v1/apply](apply.md) - GET The change waiting for confirmation, if any; POST Commit and apply several change sets as one transaction.
* [/api/v1/assistant-conversations/{id}/export](assistant-conversations-id-export.md) - GET One of the caller's conversations as Markdown.
* [/api/v1/assistant-conversations/{id}](assistant-conversations-id.md) - DELETE Delete one of the caller's conversations; GET One of the caller's conversations with its turns.
* [/api/v1/assistant-conversations](assistant-conversations.md) - GET The caller's own conversations, newest first.
* [/api/v1/assistant/health/probe](assistant-health-probe.md) - POST As GET /api/v1/assistant/health, and ask the model one test question with one tool.
* [/api/v1/assistant/health](assistant-health.md) - GET The assistant's chain on this node (node settings, model, address, reachability, use, last failure) for whoever may read the model endpoints.
* [/api/v1/assistant-proposals/{id}/{action}](assistant-proposals-id-action.md) - POST Accept (into a new change set of the caller, or the one named) or dismiss one of the caller's proposals, with the hash shown; nothing is applied.
* [/api/v1/assistant-proposals/{id}](assistant-proposals-id.md) - GET One of the caller's proposals with its ops, for Edit first.
* [/api/v1/assistant/turns](assistant-turns.md) - POST Ask a question: the answer streams as server-sent events (step, a2ui, done, turn; error).
* [/api/v1/assistant](assistant.md) - GET Whether the assistant can be asked here, why not, its model's name, location and size, and whether the caller may ask.
* [/api/v1/audit](audit.md) - GET The newest audit rows: logins, configuration changes, applies, rollbacks and privileged operations.
* [/api/v1/bgp-neighbors/{id}/effective](bgp-neighbors-id-effective.md) - GET The BGP neighbor as one site or node sees it, with the origin of every overridden field.
* [/api/v1/bgp-neighbors/{id}/references](bgp-neighbors-id-references.md) - GET What this BGP neighbor uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/bgp-neighbors/{id}/used-by](bgp-neighbors-id-used-by.md) - GET List the objects that reference this BGP neighbor.
* [/api/v1/bgp-neighbors/{id}/uses](bgp-neighbors-id-uses.md) - GET List the objects this BGP neighbor references.
* [/api/v1/bgp-neighbors/{id}](bgp-neighbors-id.md) - DELETE Delete a BGP neighbor; GET Read a BGP neighbor; PUT Replace a BGP neighbor.
* [/api/v1/bgp-neighbors](bgp-neighbors.md) - GET List BGP neighbor objects; POST Create a BGP neighbor.
* [/api/v1/bonds/{id}/effective](bonds-id-effective.md) - GET The Bond as one site or node sees it, with the origin of every overridden field.
* [/api/v1/bonds/{id}/references](bonds-id-references.md) - GET What this Bond uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/bonds/{id}/used-by](bonds-id-used-by.md) - GET List the objects that reference this Bond.
* [/api/v1/bonds/{id}/uses](bonds-id-uses.md) - GET List the objects this Bond references.
* [/api/v1/bonds/{id}](bonds-id.md) - DELETE Delete a Bond; GET Read a Bond; PUT Replace a Bond.
* [/api/v1/bonds](bonds.md) - GET List Bond objects; POST Create a Bond.
* [/api/v1/bridges/{id}/effective](bridges-id-effective.md) - GET The Bridge as one site or node sees it, with the origin of every overridden field.
* [/api/v1/bridges/{id}/references](bridges-id-references.md) - GET What this Bridge uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/bridges/{id}/used-by](bridges-id-used-by.md) - GET List the objects that reference this Bridge.
* [/api/v1/bridges/{id}/uses](bridges-id-uses.md) - GET List the objects this Bridge references.
* [/api/v1/bridges/{id}](bridges-id.md) - DELETE Delete a Bridge; GET Read a Bridge; PUT Replace a Bridge.
* [/api/v1/bridges](bridges.md) - GET List Bridge objects; POST Create a Bridge.
* [/api/v1/captive-portals/{id}/effective](captive-portals-id-effective.md) - GET The Captive portal as one site or node sees it, with the origin of every overridden field.
* [/api/v1/captive-portals/{id}/references](captive-portals-id-references.md) - GET What this Captive portal uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/captive-portals/{id}/used-by](captive-portals-id-used-by.md) - GET List the objects that reference this Captive portal.
* [/api/v1/captive-portals/{id}/uses](captive-portals-id-uses.md) - GET List the objects this Captive portal references.
* [/api/v1/captive-portals/{id}](captive-portals-id.md) - DELETE Delete a Captive portal; GET Read a Captive portal; PUT Replace a Captive portal.
* [/api/v1/captive-portals](captive-portals.md) - GET List Captive portal objects; POST Create a Captive portal.
* [/api/v1/certificate-authorities/{id}/effective](certificate-authorities-id-effective.md) - GET The Certificate authority as one site or node sees it, with the origin of every overridden field.
* [/api/v1/certificate-authorities/{id}/references](certificate-authorities-id-references.md) - GET What this Certificate authority uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/certificate-authorities/{id}/used-by](certificate-authorities-id-used-by.md) - GET List the objects that reference this Certificate authority.
* [/api/v1/certificate-authorities/{id}/uses](certificate-authorities-id-uses.md) - GET List the objects this Certificate authority references.
* [/api/v1/certificate-authorities/{id}](certificate-authorities-id.md) - DELETE Delete a Certificate authority; GET Read a Certificate authority; PUT Replace a Certificate authority.
* [/api/v1/certificate-authorities](certificate-authorities.md) - GET List Certificate authority objects; POST Create a Certificate authority.
* [/api/v1/certificates/{id}/effective](certificates-id-effective.md) - GET The Certificate as one site or node sees it, with the origin of every overridden field.
* [/api/v1/certificates/{id}/references](certificates-id-references.md) - GET What this Certificate uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/certificates/{id}/used-by](certificates-id-used-by.md) - GET List the objects that reference this Certificate.
* [/api/v1/certificates/{id}/uses](certificates-id-uses.md) - GET List the objects this Certificate references.
* [/api/v1/certificates/{id}](certificates-id.md) - DELETE Delete a Certificate; GET Read a Certificate; PUT Replace a Certificate.
* [/api/v1/certificates](certificates.md) - GET List Certificate objects; POST Create a Certificate.
* [/api/v1/changesets/{id}](changesets-id.md) - DELETE Discard a change set; GET A change set with the diff it would produce now.
* [/api/v1/changesets](changesets.md) - GET List change sets; POST Create an empty change set.
* [/api/v1/check-exceptions/{id}/effective](check-exceptions-id-effective.md) - GET The Intended finding as one site or node sees it, with the origin of every overridden field.
* [/api/v1/check-exceptions/{id}/references](check-exceptions-id-references.md) - GET What this Intended finding uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/check-exceptions/{id}/used-by](check-exceptions-id-used-by.md) - GET List the objects that reference this Intended finding.
* [/api/v1/check-exceptions/{id}/uses](check-exceptions-id-uses.md) - GET List the objects this Intended finding references.
* [/api/v1/check-exceptions/{id}](check-exceptions-id.md) - DELETE Delete a Intended finding; GET Read a Intended finding; PUT Replace a Intended finding.
* [/api/v1/check-exceptions](check-exceptions.md) - GET List Intended finding objects; POST Create a Intended finding.
* [/api/v1/cluster/init](cluster-init.md) - POST Make this node the first member of a new cluster; its model becomes the cluster's.
* [/api/v1/cluster/join](cluster-join.md) - POST Make this node a member of the cluster a join token is for; the node has to be empty.
* [/api/v1/cluster/members/{id}/{action}](cluster-members-id-action.md) - POST promote a member to voter or demote it.
* [/api/v1/cluster/members/{id}](cluster-members-id.md) - DELETE Remove a member and revoke its certificate.
* [/api/v1/cluster-nodes/{id}/effective](cluster-nodes-id-effective.md) - GET The Cluster node as one site or node sees it, with the origin of every overridden field.
* [/api/v1/cluster-nodes/{id}/references](cluster-nodes-id-references.md) - GET What this Cluster node uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/cluster-nodes/{id}/used-by](cluster-nodes-id-used-by.md) - GET List the objects that reference this Cluster node.
* [/api/v1/cluster-nodes/{id}/uses](cluster-nodes-id-uses.md) - GET List the objects this Cluster node references.
* [/api/v1/cluster-nodes/{id}](cluster-nodes-id.md) - DELETE Delete a Cluster node; GET Read a Cluster node; PUT Replace a Cluster node.
* [/api/v1/cluster-nodes](cluster-nodes.md) - GET List Cluster node objects; POST Create a Cluster node.
* [/api/v1/cluster/override](cluster-override.md) - DELETE End the local override; returns its changes for review; POST Change what runs on this member only while it is cut off; break-glass administrators only; the model is not touched.
* [/api/v1/cluster/sign-ins/move](cluster-sign-ins-move.md) - POST Move the cluster's sign-ins to the leader without waiting for every member to run a build that keeps them so; audited.
* [/api/v1/cluster/snapshot](cluster-snapshot.md) - POST Write the consensus state to a snapshot now, so that a backup made next holds it.
* [/api/v1/cluster/token](cluster-token.md) - POST Issue a join token: good once, for a limited time.
* [/api/v1/cluster/transfer](cluster-transfer.md) - POST Hand leadership to another voter.
* [/api/v1/cluster](cluster.md) - GET The cluster as this member sees it.
* [/api/v1/consistency](consistency.md) - GET Where the model disagrees with itself or with the network (records to nothing, copies of hosts, leases elsewhere, hosts unseen, shared addresses, NAC MACs, interfaces by name), as findings with fixes.
* [/api/v1/anomalies/{id}/{action}](console-anomalies-id-action.md) - A route of the console (outside /api/v1): POST: needs diagnose on interfaces or firewall or routing.
* [/api/baseline/reset](console-baseline-reset.md) - A route of the console (outside /api/v1): any method: needs diagnose on interfaces or firewall or routing.
* [/api/capture/clear](console-capture-clear.md) - A route of the console (outside /api/v1): any method: needs capture.start on firewall or interfaces.
* [/api/capture/start](console-capture-start.md) - A route of the console (outside /api/v1): any method: needs capture.start on firewall or interfaces.
* [/api/capture/stop](console-capture-stop.md) - A route of the console (outside /api/v1): any method: needs capture.start on firewall or interfaces.
* [/api/v1/changes/seen](console-changes-seen.md) - A route of the console (outside /api/v1): POST: needs a signed-in session.
* [/api/v1/changes/since](console-changes-since.md) - A route of the console (outside /api/v1): GET: needs a signed-in session.
* [/config](console-config.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/connect](console-connect.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/conntrack/flush](console-conntrack-flush.md) - A route of the console (outside /api/v1): any method: needs update on firewall.
* [/console/_gallery](console-console-_gallery.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/console/session](console-console-session.md) - A route of the console (outside /api/v1): GET: needs a signed-in session.
* [/api/device/nmap-scan](console-device-nmap-scan.md) - A route of the console (outside /api/v1): any method: needs scan.start on discovery.
* [/api/device/scan](console-device-scan.md) - A route of the console (outside /api/v1): any method: needs scan.start on discovery.
* [/api/devices/{id}](console-devices-id.md) - A route of the console (outside /api/v1): GET: needs view on discovery.
* [/api/devices/suggestions](console-devices-suggestions.md) - A route of the console (outside /api/v1): GET: needs view on discovery.
* [/api/firewall/rendered](console-firewall-rendered.md) - A route of the console (outside /api/v1): any method: needs view on firewall.
* [/api/firewall/reset-counter](console-firewall-reset-counter.md) - A route of the console (outside /api/v1): any method: needs update on firewall.
* [/api/firewall/view](console-firewall-view.md) - A route of the console (outside /api/v1): any method: needs view on firewall.
* [/api/flows/external](console-flows-external.md) - A route of the console (outside /api/v1): GET: needs view on firewall or interfaces.
* [/api/live](console-live.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/me/passwd](console-me-passwd.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/me/totp/confirm](console-me-totp-confirm.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/me/totp/disable](console-me-totp-disable.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/me/totp/enroll](console-me-totp-enroll.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/me](console-me.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/v1/metrics](console-metrics.md) - A route of the console (outside /api/v1): GET: needs a signed-in session.
* [/api/pam/approve](console-pam-approve.md) - A route of the console (outside /api/v1): any method: needs an approver's or an administrator's role.
* [/api/pam/breakglass](console-pam-breakglass.md) - A route of the console (outside /api/v1): any method: needs a permission for everything (an administrator).
* [/api/pam/deny](console-pam-deny.md) - A route of the console (outside /api/v1): any method: needs an approver's or an administrator's role.
* [/api/pam/request](console-pam-request.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/pam/revoke](console-pam-revoke.md) - A route of the console (outside /api/v1): any method: needs delete on access.
* [/api/pam/sessions/{grant}/recordings](console-pam-sessions-grant-recordings.md) - A route of the console (outside /api/v1): GET: needs view on access.
* [/api/pam/sessions/{grant}/tunnel](console-pam-sessions-grant-tunnel.md) - A route of the console (outside /api/v1): GET: needs a signed-in session.
* [/api/pam/ssh/cert](console-pam-ssh-cert.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/pam/ssh/host-cert](console-pam-ssh-host-cert.md) - A route of the console (outside /api/v1): any method: needs update on access.
* [/api/pam](console-pam.md) - A route of the console (outside /api/v1): any method: needs view on access.
* [/api/probe](console-probe.md) - A route of the console (outside /api/v1): any method: needs diagnose on interfaces or firewall or routing.
* [/](console-root.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/series](console-series.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/session/detail](console-session-detail.md) - A route of the console (outside /api/v1): any method: needs view on access.
* [/api/session/snapshot](console-session-snapshot.md) - A route of the console (outside /api/v1): any method: needs view on access.
* [/api/sessions](console-sessions.md) - A route of the console (outside /api/v1): any method: needs view on access.
* [/api/settings](console-settings.md) - A route of the console (outside /api/v1): any method: needs a permission for everything (an administrator).
* [/api/snapshot](console-snapshot.md) - A route of the console (outside /api/v1): any method: needs a signed-in session.
* [/api/v1/summary/send](console-summary-send.md) - A route of the console (outside /api/v1): POST: needs diagnose on interfaces or firewall or routing.
* [/api/v1/summary](console-summary.md) - A route of the console (outside /api/v1): GET: needs a signed-in session.
* [/api/v1/system/updates/check](console-system-updates-check.md) - A route of the console (outside /api/v1): POST: needs update on system.
* [/api/v1/system/updates/install](console-system-updates-install.md) - A route of the console (outside /api/v1): POST: needs update on system.
* [/api/v1/system/updates/reboot](console-system-updates-reboot.md) - A route of the console (outside /api/v1): POST: needs update on system.
* [/api/v1/system/updates/rollback](console-system-updates-rollback.md) - A route of the console (outside /api/v1): POST: needs update on system.
* [/api/v1/system/updates](console-system-updates.md) - A route of the console (outside /api/v1): GET: needs view on system.
* [/api/tcpdump/download](console-tcpdump-download.md) - A route of the console (outside /api/v1): GET: needs tcpdump.start on firewall or interfaces.
* [/api/tcpdump/remove](console-tcpdump-remove.md) - A route of the console (outside /api/v1): any method: needs tcpdump.start on firewall or interfaces.
* [/api/tcpdump/start](console-tcpdump-start.md) - A route of the console (outside /api/v1): any method: needs tcpdump.start on firewall or interfaces.
* [/api/tcpdump/stop](console-tcpdump-stop.md) - A route of the console (outside /api/v1): any method: needs tcpdump.start on firewall or interfaces.
* [/api/test/live-push](console-test-live-push.md) - A route of the console (outside /api/v1): POST: needs a permission for everything (an administrator).
* [/api/test/observe](console-test-observe.md) - A route of the console (outside /api/v1): POST: needs a permission for everything (an administrator).
* [/api/test/portal-preview](console-test-portal-preview.md) - A route of the console (outside /api/v1): GET: needs a permission for everything (an administrator).
* [/api/v1/wall-displays/pair](console-wall-displays-pair.md) - A route of the console (outside /api/v1): POST: needs create on system.
* [/api/wifi/roaming](console-wifi-roaming.md) - A route of the console (outside /api/v1): GET: needs view on interfaces.
* [/api/v1/credentials/{id}/effective](credentials-id-effective.md) - GET The Credential as one site or node sees it, with the origin of every overridden field.
* [/api/v1/credentials/{id}/references](credentials-id-references.md) - GET What this Credential uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/credentials/{id}/test](credentials-id-test.md) - POST Try a credential for every object that uses it, the way that object does; needs the right to change credentials.
* [/api/v1/credentials/{id}/used-by](credentials-id-used-by.md) - GET List the objects that reference this Credential.
* [/api/v1/credentials/{id}/uses](credentials-id-uses.md) - GET List the objects this Credential references.
* [/api/v1/credentials/{id}/value](credentials-id-value.md) - PUT Write a credential's value to the node's secret store; the credential records that it is set, when and by whom.
* [/api/v1/credentials/{id}](credentials-id.md) - DELETE Delete a Credential; GET Read a Credential; PUT Replace a Credential.
* [/api/v1/credentials/status](credentials-status.md) - GET The last test of each credential, by credential id.
* [/api/v1/credentials](credentials.md) - GET List Credential objects; POST Create a Credential.
* [/api/v1/data-defaults/{id}/effective](data-defaults-id-effective.md) - GET The Default data as one site or node sees it, with the origin of every overridden field.
* [/api/v1/data-defaults/{id}/references](data-defaults-id-references.md) - GET What this Default data uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/data-defaults/{id}/used-by](data-defaults-id-used-by.md) - GET List the objects that reference this Default data.
* [/api/v1/data-defaults/{id}/uses](data-defaults-id-uses.md) - GET List the objects this Default data references.
* [/api/v1/data-defaults/{id}](data-defaults-id.md) - DELETE Delete a Default data; GET Read a Default data; PUT Replace a Default data.
* [/api/v1/data-defaults](data-defaults.md) - GET List Default data objects; POST Create a Default data.
* [/api/v1/device-certificates/{id}/effective](device-certificates-id-effective.md) - GET The Device certificate as one site or node sees it, with the origin of every overridden field.
* [/api/v1/device-certificates/{id}/references](device-certificates-id-references.md) - GET What this Device certificate uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/device-certificates/{id}/used-by](device-certificates-id-used-by.md) - GET List the objects that reference this Device certificate.
* [/api/v1/device-certificates/{id}/uses](device-certificates-id-uses.md) - GET List the objects this Device certificate references.
* [/api/v1/device-certificates/{id}](device-certificates-id.md) - DELETE Delete a Device certificate; GET Read a Device certificate; PUT Replace a Device certificate.
* [/api/v1/device-certificates](device-certificates.md) - GET List Device certificate objects; POST Create a Device certificate.
* [/api/v1/device-classes/{id}/effective](device-classes-id-effective.md) - GET The Device class as one site or node sees it, with the origin of every overridden field.
* [/api/v1/device-classes/{id}/references](device-classes-id-references.md) - GET What this Device class uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/device-classes/{id}/used-by](device-classes-id-used-by.md) - GET List the objects that reference this Device class.
* [/api/v1/device-classes/{id}/uses](device-classes-id-uses.md) - GET List the objects this Device class references.
* [/api/v1/device-classes/{id}](device-classes-id.md) - DELETE Delete a Device class; GET Read a Device class; PUT Replace a Device class.
* [/api/v1/device-classes](device-classes.md) - GET List Device class objects; POST Create a Device class.
* [/api/v1/device-merges/{id}/effective](device-merges-id-effective.md) - GET The Device merge as one site or node sees it, with the origin of every overridden field.
* [/api/v1/device-merges/{id}/references](device-merges-id-references.md) - GET What this Device merge uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/device-merges/{id}/used-by](device-merges-id-used-by.md) - GET List the objects that reference this Device merge.
* [/api/v1/device-merges/{id}/uses](device-merges-id-uses.md) - GET List the objects this Device merge references.
* [/api/v1/device-merges/{id}](device-merges-id.md) - DELETE Delete a Device merge; GET Read a Device merge; PUT Replace a Device merge.
* [/api/v1/device-merges](device-merges.md) - GET List Device merge objects; POST Create a Device merge.
* [/api/v1/dhcp/leases](dhcp-leases.md) - GET The addresses this node's DHCP servers handed out, newest expiry first.
* [/api/v1/dhcp-relays/{id}/effective](dhcp-relays-id-effective.md) - GET The DHCP relay as one site or node sees it, with the origin of every overridden field.
* [/api/v1/dhcp-relays/{id}/references](dhcp-relays-id-references.md) - GET What this DHCP relay uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/dhcp-relays/{id}/used-by](dhcp-relays-id-used-by.md) - GET List the objects that reference this DHCP relay.
* [/api/v1/dhcp-relays/{id}/uses](dhcp-relays-id-uses.md) - GET List the objects this DHCP relay references.
* [/api/v1/dhcp-relays/{id}](dhcp-relays-id.md) - DELETE Delete a DHCP relay; GET Read a DHCP relay; PUT Replace a DHCP relay.
* [/api/v1/dhcp-relays](dhcp-relays.md) - GET List DHCP relay objects; POST Create a DHCP relay.
* [/api/v1/dhcp-scopes/{id}/effective](dhcp-scopes-id-effective.md) - GET The DHCP scope as one site or node sees it, with the origin of every overridden field.
* [/api/v1/dhcp-scopes/{id}/references](dhcp-scopes-id-references.md) - GET What this DHCP scope uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/dhcp-scopes/{id}/used-by](dhcp-scopes-id-used-by.md) - GET List the objects that reference this DHCP scope.
* [/api/v1/dhcp-scopes/{id}/uses](dhcp-scopes-id-uses.md) - GET List the objects this DHCP scope references.
* [/api/v1/dhcp-scopes/{id}](dhcp-scopes-id.md) - DELETE Delete a DHCP scope; GET Read a DHCP scope; PUT Replace a DHCP scope.
* [/api/v1/dhcp-scopes](dhcp-scopes.md) - GET List DHCP scope objects; POST Create a DHCP scope.
* [/api/v1/dhcpv6-clients/{id}/effective](dhcpv6-clients-id-effective.md) - GET The DHCPv6 client as one site or node sees it, with the origin of every overridden field.
* [/api/v1/dhcpv6-clients/{id}/references](dhcpv6-clients-id-references.md) - GET What this DHCPv6 client uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/dhcpv6-clients/{id}/used-by](dhcpv6-clients-id-used-by.md) - GET List the objects that reference this DHCPv6 client.
* [/api/v1/dhcpv6-clients/{id}/uses](dhcpv6-clients-id-uses.md) - GET List the objects this DHCPv6 client references.
* [/api/v1/dhcpv6-clients/{id}](dhcpv6-clients-id.md) - DELETE Delete a DHCPv6 client; GET Read a DHCPv6 client; PUT Replace a DHCPv6 client.
* [/api/v1/dhcpv6-clients](dhcpv6-clients.md) - GET List DHCPv6 client objects; POST Create a DHCPv6 client.
* [/api/v1/diagnose](diagnose.md) - POST Follow one connection through this node: the kernel's route, zones, destination NAT, the deciding rule, source NAT, IPS inspection, intelligence on both ends, logged packets and tracked connections; changes nothing.
* [/api/v1/dns-records/{id}/effective](dns-records-id-effective.md) - GET The DNS record as one site or node sees it, with the origin of every overridden field.
* [/api/v1/dns-records/{id}/references](dns-records-id-references.md) - GET What this DNS record uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/dns-records/{id}/used-by](dns-records-id-used-by.md) - GET List the objects that reference this DNS record.
* [/api/v1/dns-records/{id}/uses](dns-records-id-uses.md) - GET List the objects this DNS record references.
* [/api/v1/dns-records/{id}](dns-records-id.md) - DELETE Delete a DNS record; GET Read a DNS record; PUT Replace a DNS record.
* [/api/v1/dns-records](dns-records.md) - GET List DNS record objects; POST Create a DNS record.
* [/api/v1/dns-resolvers/{id}/effective](dns-resolvers-id-effective.md) - GET The DNS resolver as one site or node sees it, with the origin of every overridden field.
* [/api/v1/dns-resolvers/{id}/references](dns-resolvers-id-references.md) - GET What this DNS resolver uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/dns-resolvers/{id}/used-by](dns-resolvers-id-used-by.md) - GET List the objects that reference this DNS resolver.
* [/api/v1/dns-resolvers/{id}/uses](dns-resolvers-id-uses.md) - GET List the objects this DNS resolver references.
* [/api/v1/dns-resolvers/{id}](dns-resolvers-id.md) - DELETE Delete a DNS resolver; GET Read a DNS resolver; PUT Replace a DNS resolver.
* [/api/v1/dns-resolvers](dns-resolvers.md) - GET List DNS resolver objects; POST Create a DNS resolver.
* [/api/v1/dynamic-dns/{id}/effective](dynamic-dns-id-effective.md) - GET The Dynamic DNS as one site or node sees it, with the origin of every overridden field.
* [/api/v1/dynamic-dns/{id}/references](dynamic-dns-id-references.md) - GET What this Dynamic DNS uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/dynamic-dns/{id}/update](dynamic-dns-id-update.md) - POST Update a dynamic DNS entry's names now, on this node, whatever is due; needs the action dynamic_dns.update on the entry and is audited.
* [/api/v1/dynamic-dns/{id}/used-by](dynamic-dns-id-used-by.md) - GET List the objects that reference this Dynamic DNS.
* [/api/v1/dynamic-dns/{id}/uses](dynamic-dns-id-uses.md) - GET List the objects this Dynamic DNS references.
* [/api/v1/dynamic-dns/{id}](dynamic-dns-id.md) - DELETE Delete a Dynamic DNS; GET Read a Dynamic DNS; PUT Replace a Dynamic DNS.
* [/api/v1/dynamic-dns/presets](dynamic-dns-presets.md) - GET The providers that speak dyndns2 this node knows, with their update URLs (data: <storage>/dynamic-dns-presets.json replaces the shipped list).
* [/api/v1/dynamic-dns](dynamic-dns.md) - GET List Dynamic DNS objects; POST Create a Dynamic DNS.
* [/api/v1/enforcement](enforcement.md) - GET Whether each kind, and the objects of ?kind= or with ?ids= (comma-separated), is applied, pending, failed, n/a here or stored only on this node.
* [/api/v1/events](events.md) - GET Server-sent events: 'change' per committed record, 'apply' per apply outcome.
* [/api/v1/export](export.md) - GET The whole model including secrets (backup); needs system:write.
* [/api/v1/extdata/attribution](extdata-attribution.md) - GET What to show next to enriched values: the reference sources that answer countries and networks, every enabled source with its publisher, licence and attribution, and the registries built in (OUI, IANA).
* [/api/v1/extdata/{key}/accept](extdata-key-accept.md) - POST Make the version held back the source's records; needs update on the source and is audited.
* [/api/v1/extdata/{key}/entries](extdata-key-entries.md) - GET A data object's entries, searched and paged: a source's records with the fields it keeps, a list's networks, a country's or an AS's ranges, a region's countries, a category's sources.
* [/api/v1/extdata/{key}/export](extdata-key-export.md) - GET A data object's entries as a file: a source as plain, csv, json or stix21; a list, a country or an AS as plain or csv.
* [/api/v1/extdata/{key}/history/{update}](extdata-key-history-update.md) - GET One update of a source with the entries it added and removed (lists, up to 20,000) or its per-country and per-AS summary and moves (reference sources).
* [/api/v1/extdata/{key}/history](extdata-key-history.md) - GET A source's updates, newest first, each with its result (applied, unchanged, held back, failed), counts and summary; and the version held back, if any.
* [/api/v1/extdata/{key}/matches](extdata-key-matches.md) - GET Per day how often traffic of a data object was blocked, allowed, refused by DNS filtering or dropped early, by who counted it (flows, the firewall log, DNS); and the rules whose only external data object it is, with their hits since applied.
* [/api/v1/extdata/{key}/preview](extdata-key-preview.md) - GET What the PreviewCard shows of a data object: contents, freshness, today's matches, what uses it (what the caller may read) and the one warning that matters; cached for a minute.
* [/api/v1/extdata/{key}/usage](extdata-key-usage.md) - GET The objects of the model that use a data object: intel aliases' selectors, rule locations, regions, DNS filtering and IPS categories, and for a source whatever uses its category; derived, never stored.
* [/api/v1/extdata/{key}](extdata-key.md) - GET One data object by its key: source:<id>, list:<id>, ips:<id>, region:<id>, country:DE, as:3320 or category:c2.
* [/api/v1/extdata/lookup](extdata-lookup.md) - GET What the external data says of an address, a network, a domain or an AS (AS3320): the matched range and its size, country and AS with the source and update time of each, the network kind and why, services, every threat list checked (listed or not), an AS's totals, and the attribution of every source shown; answered from the node's stores only.
* [/api/v1/extdata](extdata.md) - GET The catalogue of external data: every threat list, service range, reference source, operator list, IPS rule source, region and category, with what its store says of it.
* [/api/v1/fabrics/{id}/effective](fabrics-id-effective.md) - GET The Fabric as one site or node sees it, with the origin of every overridden field.
* [/api/v1/fabrics/{id}/references](fabrics-id-references.md) - GET What this Fabric uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/fabrics/{id}/used-by](fabrics-id-used-by.md) - GET List the objects that reference this Fabric.
* [/api/v1/fabrics/{id}/uses](fabrics-id-uses.md) - GET List the objects this Fabric references.
* [/api/v1/fabrics/{id}](fabrics-id.md) - DELETE Delete a Fabric; GET Read a Fabric; PUT Replace a Fabric.
* [/api/v1/fabrics](fabrics.md) - GET List Fabric objects; POST Create a Fabric.
* [/api/v1/fence-devices/{id}/effective](fence-devices-id-effective.md) - GET The Fence device as one site or node sees it, with the origin of every overridden field.
* [/api/v1/fence-devices/{id}/references](fence-devices-id-references.md) - GET What this Fence device uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/fence-devices/{id}/status](fence-devices-id-status.md) - GET Ask a fence device for its node's power state, which checks its address and credentials.
* [/api/v1/fence-devices/{id}/used-by](fence-devices-id-used-by.md) - GET List the objects that reference this Fence device.
* [/api/v1/fence-devices/{id}/uses](fence-devices-id-uses.md) - GET List the objects this Fence device references.
* [/api/v1/fence-devices/{id}](fence-devices-id.md) - DELETE Delete a Fence device; GET Read a Fence device; PUT Replace a Fence device.
* [/api/v1/fence-devices](fence-devices.md) - GET List Fence device objects; POST Create a Fence device.
* [/api/v1/filter-rules/{id}/effective](filter-rules-id-effective.md) - GET The Filter rule as one site or node sees it, with the origin of every overridden field.
* [/api/v1/filter-rules/{id}/references](filter-rules-id-references.md) - GET What this Filter rule uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/filter-rules/{id}/used-by](filter-rules-id-used-by.md) - GET List the objects that reference this Filter rule.
* [/api/v1/filter-rules/{id}/uses](filter-rules-id-uses.md) - GET List the objects this Filter rule references.
* [/api/v1/filter-rules/{id}](filter-rules-id.md) - DELETE Delete a Filter rule; GET Read a Filter rule; PUT Replace a Filter rule.
* [/api/v1/filter-rules](filter-rules.md) - GET List Filter rule objects; POST Create a Filter rule.
* [/api/v1/firewall-policies/{id}/effective](firewall-policies-id-effective.md) - GET The Firewall policy as one site or node sees it, with the origin of every overridden field.
* [/api/v1/firewall-policies/{id}/references](firewall-policies-id-references.md) - GET What this Firewall policy uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/firewall-policies/{id}/used-by](firewall-policies-id-used-by.md) - GET List the objects that reference this Firewall policy.
* [/api/v1/firewall-policies/{id}/uses](firewall-policies-id-uses.md) - GET List the objects this Firewall policy references.
* [/api/v1/firewall-policies/{id}](firewall-policies-id.md) - DELETE Delete a Firewall policy; GET Read a Firewall policy; PUT Replace a Firewall policy.
* [/api/v1/firewall-policies](firewall-policies.md) - GET List Firewall policy objects; POST Create a Firewall policy.
* [/api/v1/firmware-baselines/{id}/effective](firmware-baselines-id-effective.md) - GET The Firmware baseline as one site or node sees it, with the origin of every overridden field.
* [/api/v1/firmware-baselines/{id}/references](firmware-baselines-id-references.md) - GET What this Firmware baseline uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/firmware-baselines/{id}/used-by](firmware-baselines-id-used-by.md) - GET List the objects that reference this Firmware baseline.
* [/api/v1/firmware-baselines/{id}/uses](firmware-baselines-id-uses.md) - GET List the objects this Firmware baseline references.
* [/api/v1/firmware-baselines/{id}](firmware-baselines-id.md) - DELETE Delete a Firmware baseline; GET Read a Firmware baseline; PUT Replace a Firmware baseline.
* [/api/v1/firmware-baselines](firmware-baselines.md) - GET List Firmware baseline objects; POST Create a Firmware baseline.
* [/api/v1/flows/sites](flows-sites.md) - GET Connections seen at more than one member, with where, over which tunnel and path; query all=1 adds the rest.
* [/api/v1/gateways/{id}/effective](gateways-id-effective.md) - GET The Gateway as one site or node sees it, with the origin of every overridden field.
* [/api/v1/gateways/{id}/references](gateways-id-references.md) - GET What this Gateway uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/gateways/{id}/used-by](gateways-id-used-by.md) - GET List the objects that reference this Gateway.
* [/api/v1/gateways/{id}/uses](gateways-id-uses.md) - GET List the objects this Gateway references.
* [/api/v1/gateways/{id}](gateways-id.md) - DELETE Delete a Gateway; GET Read a Gateway; PUT Replace a Gateway.
* [/api/v1/gateways](gateways.md) - GET List Gateway objects; POST Create a Gateway.
* [/api/v1/geo-regions/{id}/effective](geo-regions-id-effective.md) - GET The Region as one site or node sees it, with the origin of every overridden field.
* [/api/v1/geo-regions/{id}/references](geo-regions-id-references.md) - GET What this Region uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/geo-regions/{id}/used-by](geo-regions-id-used-by.md) - GET List the objects that reference this Region.
* [/api/v1/geo-regions/{id}/uses](geo-regions-id-uses.md) - GET List the objects this Region references.
* [/api/v1/geo-regions/{id}](geo-regions-id.md) - DELETE Delete a Region; GET Read a Region; PUT Replace a Region.
* [/api/v1/geo-regions](geo-regions.md) - GET List Region objects; POST Create a Region.
* [/api/v1/groups/{id}/effective](groups-id-effective.md) - GET The Group as one site or node sees it, with the origin of every overridden field.
* [/api/v1/groups/{id}/references](groups-id-references.md) - GET What this Group uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/groups/{id}/used-by](groups-id-used-by.md) - GET List the objects that reference this Group.
* [/api/v1/groups/{id}/uses](groups-id-uses.md) - GET List the objects this Group references.
* [/api/v1/groups/{id}](groups-id.md) - DELETE Delete a Group; GET Read a Group; PUT Replace a Group.
* [/api/v1/groups](groups.md) - GET List Group objects; POST Create a Group.
* [/api/v1/ha-pairs/{id}/effective](ha-pairs-id-effective.md) - GET The HA pair as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ha-pairs/{id}/references](ha-pairs-id-references.md) - GET What this HA pair uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ha-pairs/{id}/used-by](ha-pairs-id-used-by.md) - GET List the objects that reference this HA pair.
* [/api/v1/ha-pairs/{id}/uses](ha-pairs-id-uses.md) - GET List the objects this HA pair references.
* [/api/v1/ha-pairs/{id}](ha-pairs-id.md) - DELETE Delete a HA pair; GET Read a HA pair; PUT Replace a HA pair.
* [/api/v1/ha-pairs](ha-pairs.md) - GET List HA pair objects; POST Create a HA pair.
* [/api/v1/ha/stonith](ha-stonith.md) - POST Power this node's HA partner off through its fence device when it does not answer; keepalived asks when the node takes over.
* [/api/v1/history/{index}/revert](history-index-revert.md) - POST Undo one record through the normal apply path.
* [/api/v1/history/verify](history-verify.md) - GET Checks the hash chain of the configuration log.
* [/api/v1/history](history.md) - GET Committed records, newest first, with before and after per object.
* [/api/v1/holiday-calendars/{id}/effective](holiday-calendars-id-effective.md) - GET The Holiday calendar as one site or node sees it, with the origin of every overridden field.
* [/api/v1/holiday-calendars/{id}/references](holiday-calendars-id-references.md) - GET What this Holiday calendar uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/holiday-calendars/{id}/used-by](holiday-calendars-id-used-by.md) - GET List the objects that reference this Holiday calendar.
* [/api/v1/holiday-calendars/{id}/uses](holiday-calendars-id-uses.md) - GET List the objects this Holiday calendar references.
* [/api/v1/holiday-calendars/{id}](holiday-calendars-id.md) - DELETE Delete a Holiday calendar; GET Read a Holiday calendar; PUT Replace a Holiday calendar.
* [/api/v1/holiday-calendars](holiday-calendars.md) - GET List Holiday calendar objects; POST Create a Holiday calendar.
* [/api/v1/host-groups/{id}/effective](host-groups-id-effective.md) - GET The Host group as one site or node sees it, with the origin of every overridden field.
* [/api/v1/host-groups/{id}/references](host-groups-id-references.md) - GET What this Host group uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/host-groups/{id}/used-by](host-groups-id-used-by.md) - GET List the objects that reference this Host group.
* [/api/v1/host-groups/{id}/uses](host-groups-id-uses.md) - GET List the objects this Host group references.
* [/api/v1/host-groups/{id}](host-groups-id.md) - DELETE Delete a Host group; GET Read a Host group; PUT Replace a Host group.
* [/api/v1/host-groups](host-groups.md) - GET List Host group objects; POST Create a Host group.
* [/api/v1/hosts/{id}/effective](hosts-id-effective.md) - GET The Host as one site or node sees it, with the origin of every overridden field.
* [/api/v1/hosts/{id}/references](hosts-id-references.md) - GET What this Host uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/hosts/{id}/release](hosts-id-release.md) - GET What deleting a host concerns: the objects derived from it, each with detach or delete as writes, and the references that block the delete.
* [/api/v1/hosts/{id}/used-by](hosts-id-used-by.md) - GET List the objects that reference this Host.
* [/api/v1/hosts/{id}/uses](hosts-id-uses.md) - GET List the objects this Host references.
* [/api/v1/hosts/{id}](hosts-id.md) - DELETE Delete a Host; GET Read a Host; PUT Replace a Host.
* [/api/v1/hosts/related](hosts-related.md) - POST The objects a host brings with it: DNS records, reverse entries, a DHCP reservation, bound services, groups and a NAC endpoint, each with its consequence, defaults, conflicts and fixes; changes nothing.
* [/api/v1/hosts](hosts.md) - GET List Host objects; POST Create a Host.
* [/api/v1/identity-bindings](identity-bindings.md) - GET Who is at which address now: each binding's user, groups, device, source and confidence, the conflicting claims, and the WireGuard peers bound to nobody; ?address=, ?user=, ?group= and ?source= narrow it.
* [/api/v1/impact](impact.md) - POST Of the connections the node tracks now, those the change sets would stop and those they would let through; nothing is committed.
* [/api/v1/import](import.md) - POST Replace the model with a snapshot as one transaction; dry_run=1 only reports the diff.
* [/api/v1/infra-changes](infra-changes.md) - GET What changed between polls (ports, VLANs, neighbours, MACs), newest first; ?days= (7, at most 30) and ?device=.
* [/api/v1/infra-devices/{id}/config](infra-devices-id-config.md) - GET A configuration snapshot as the device reported it: ?at= (Unix seconds) or the newest.
* [/api/v1/infra-devices/{id}/diff](infra-devices-id-diff.md) - GET What changed between two snapshots: ?from= and ?to= (Unix seconds of snapshots; to empty is the newest), rows of setting, before and after.
* [/api/v1/infra-devices/{id}/macs](infra-devices-id-macs.md) - GET The MACs the device learned: MAC, VLAN, port, first and last seen (30 days).
* [/api/v1/infra-devices/{id}/read](infra-devices-id-read.md) - POST Read every section of a device this node reads now (state, addresses, configuration, inventory).
* [/api/v1/infra-devices/{id}/snapshots](infra-devices-id-snapshots.md) - GET When the device's configuration snapshots were taken (on every change and daily, kept 90 days), oldest first.
* [/api/v1/infra-devices/{id}/traffic](infra-devices-id-traffic.md) - GET Per-port traffic in and out (bit/s): ?port= (ifIndex), ?from= and ?to= (Unix seconds; the last 24 hours).
* [/api/v1/infra-devices/{id}](infra-devices-id.md) - GET One device's newest record: identity, chassis, ports with state, counters, VLANs, spanning tree, PoE and LAG, neighbours, MAC and ARP tables, when each section was read, and how reading it goes (health).
* [/api/v1/infra-discoveries/{id}/effective](infra-discoveries-id-effective.md) - GET The Infrastructure discovery as one site or node sees it, with the origin of every overridden field.
* [/api/v1/infra-discoveries/{id}/references](infra-discoveries-id-references.md) - GET What this Infrastructure discovery uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/infra-discoveries/{id}/used-by](infra-discoveries-id-used-by.md) - GET List the objects that reference this Infrastructure discovery.
* [/api/v1/infra-discoveries/{id}/uses](infra-discoveries-id-uses.md) - GET List the objects this Infrastructure discovery references.
* [/api/v1/infra-discoveries/{id}](infra-discoveries-id.md) - DELETE Delete a Infrastructure discovery; GET Read a Infrastructure discovery; PUT Replace a Infrastructure discovery.
* [/api/v1/infra-discoveries](infra-discoveries.md) - GET List Infrastructure discovery objects; POST Create a Infrastructure discovery.
* [/api/v1/infra-findings](infra-findings.md) - GET Where the network devices and this firewall disagree, and what on a device needs a look: each finding with its severity, both sides, the consequence and its actions (a fix of Testudo's side, a command to copy for the device, Mark as intended); worst first; ?device= narrows them.
* [/api/v1/infra-locate](infra-locate.md) - GET Where is it plugged in: a MAC, an address, a host or a device name resolved to its edge port (not an uplink, a blocked or aggregated link), the path to this firewall and the interface and zone its VLAN arrives in.
* [/api/v1/infra-poll](infra-poll.md) - POST Poll every infrastructure discovery that applies to this node now, as a job.
* [/api/v1/infra](infra.md) - GET The infrastructure map (ADR 0018): the devices polled over SNMP and their neighbours, the links LLDP and CDP report, and the hosts on their switch ports; running names the poll in progress.
* [/api/v1/intel/catalog](intel-catalog.md) - GET The formats intelligence sources can have and well-known sources to add; nothing is fetched.
* [/api/v1/intel/lookup](intel-lookup.md) - GET What the node's intelligence records say about an address or a DNS name (country and AS and services and threats); answered from the local store.
* [/api/v1/intel/preview](intel-preview.md) - POST Read an unsaved intelligence source once, from the content sent or from where it says: records by type, samples, rejects with the reason, overlap with the sources here; nothing is kept.
* [/api/v1/intel-sources/{id}/effective](intel-sources-id-effective.md) - GET The Intelligence source as one site or node sees it, with the origin of every overridden field.
* [/api/v1/intel-sources/{id}/export](intel-sources-id-export.md) - GET A source's records for other systems: ?format=list (one value per line), csv, json or stix21 (a bundle of indicators with stable IDs).
* [/api/v1/intel-sources/{id}/references](intel-sources-id-references.md) - GET What this Intelligence source uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/intel-sources/{id}/upload](intel-sources-id-upload.md) - POST Send the file of an upload source: its records replace the source's as its format says; the last five files are kept.
* [/api/v1/intel-sources/{id}/used-by](intel-sources-id-used-by.md) - GET List the objects that reference this Intelligence source.
* [/api/v1/intel-sources/{id}/uses](intel-sources-id-uses.md) - GET List the objects this Intelligence source references.
* [/api/v1/intel-sources/{id}](intel-sources-id.md) - DELETE Delete a Intelligence source; GET Read a Intelligence source; PUT Replace a Intelligence source.
* [/api/v1/intel-sources](intel-sources.md) - GET List Intelligence source objects; POST Create a Intelligence source.
* [/api/v1/interfaces/{id}/effective](interfaces-id-effective.md) - GET The Interface as one site or node sees it, with the origin of every overridden field.
* [/api/v1/interfaces/{id}/references](interfaces-id-references.md) - GET What this Interface uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/interfaces/{id}/used-by](interfaces-id-used-by.md) - GET List the objects that reference this Interface.
* [/api/v1/interfaces/{id}/uses](interfaces-id-uses.md) - GET List the objects this Interface references.
* [/api/v1/interfaces/{id}](interfaces-id.md) - DELETE Delete a Interface; GET Read a Interface; PUT Replace a Interface.
* [/api/v1/interfaces](interfaces.md) - GET List Interface objects; POST Create a Interface.
* [/api/v1/ips-policies/{id}/effective](ips-policies-id-effective.md) - GET The Intrusion prevention as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ips-policies/{id}/references](ips-policies-id-references.md) - GET What this Intrusion prevention uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ips-policies/{id}/used-by](ips-policies-id-used-by.md) - GET List the objects that reference this Intrusion prevention.
* [/api/v1/ips-policies/{id}/uses](ips-policies-id-uses.md) - GET List the objects this Intrusion prevention references.
* [/api/v1/ips-policies/{id}](ips-policies-id.md) - DELETE Delete a Intrusion prevention; GET Read a Intrusion prevention; PUT Replace a Intrusion prevention.
* [/api/v1/ips-policies](ips-policies.md) - GET List Intrusion prevention objects; POST Create a Intrusion prevention.
* [/api/v1/ips-rule-sources/{id}/effective](ips-rule-sources-id-effective.md) - GET The IPS rule source as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ips-rule-sources/{id}/references](ips-rule-sources-id-references.md) - GET What this IPS rule source uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ips-rule-sources/{id}/used-by](ips-rule-sources-id-used-by.md) - GET List the objects that reference this IPS rule source.
* [/api/v1/ips-rule-sources/{id}/uses](ips-rule-sources-id-uses.md) - GET List the objects this IPS rule source references.
* [/api/v1/ips-rule-sources/{id}](ips-rule-sources-id.md) - DELETE Delete a IPS rule source; GET Read a IPS rule source; PUT Replace a IPS rule source.
* [/api/v1/ips-rule-sources](ips-rule-sources.md) - GET List IPS rule source objects; POST Create a IPS rule source.
* [/api/v1/ipsec-tunnels/{id}/effective](ipsec-tunnels-id-effective.md) - GET The IPsec tunnel as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ipsec-tunnels/{id}/references](ipsec-tunnels-id-references.md) - GET What this IPsec tunnel uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ipsec-tunnels/{id}/used-by](ipsec-tunnels-id-used-by.md) - GET List the objects that reference this IPsec tunnel.
* [/api/v1/ipsec-tunnels/{id}/uses](ipsec-tunnels-id-uses.md) - GET List the objects this IPsec tunnel references.
* [/api/v1/ipsec-tunnels/{id}](ipsec-tunnels-id.md) - DELETE Delete a IPsec tunnel; GET Read a IPsec tunnel; PUT Replace a IPsec tunnel.
* [/api/v1/ipsec-tunnels](ipsec-tunnels.md) - GET List IPsec tunnel objects; POST Create a IPsec tunnel.
* [/api/v1/jobs/{id}](jobs-id.md) - DELETE Stop a running job; the one who started it, or a writer of its area; GET One job: state, progress, result or error.
* [/api/v1/jobs](jobs.md) - GET The node's long tasks the caller may see (their own, and those of areas they read), newest first; ?kind=, ?state=, ?mine=1, ?since=24h.
* [/api/v1/lb-backend-pools/{id}/effective](lb-backend-pools-id-effective.md) - GET The Backend pool as one site or node sees it, with the origin of every overridden field.
* [/api/v1/lb-backend-pools/{id}/references](lb-backend-pools-id-references.md) - GET What this Backend pool uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/lb-backend-pools/{id}/used-by](lb-backend-pools-id-used-by.md) - GET List the objects that reference this Backend pool.
* [/api/v1/lb-backend-pools/{id}/uses](lb-backend-pools-id-uses.md) - GET List the objects this Backend pool references.
* [/api/v1/lb-backend-pools/{id}](lb-backend-pools-id.md) - DELETE Delete a Backend pool; GET Read a Backend pool; PUT Replace a Backend pool.
* [/api/v1/lb-backend-pools](lb-backend-pools.md) - GET List Backend pool objects; POST Create a Backend pool.
* [/api/v1/lb/firewall-hints](lb-firewall-hints.md) - GET Per load-balancer service: whether a filter rule lets clients in, and the rule that would; nothing is created.
* [/api/v1/lb-routers/{id}/effective](lb-routers-id-effective.md) - GET The Router as one site or node sees it, with the origin of every overridden field.
* [/api/v1/lb-routers/{id}/references](lb-routers-id-references.md) - GET What this Router uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/lb-routers/{id}/used-by](lb-routers-id-used-by.md) - GET List the objects that reference this Router.
* [/api/v1/lb-routers/{id}/uses](lb-routers-id-uses.md) - GET List the objects this Router references.
* [/api/v1/lb-routers/{id}](lb-routers-id.md) - DELETE Delete a Router; GET Read a Router; PUT Replace a Router.
* [/api/v1/lb-routers](lb-routers.md) - GET List Router objects; POST Create a Router.
* [/api/v1/lb-services/{id}/effective](lb-services-id-effective.md) - GET The Load balancer service as one site or node sees it, with the origin of every overridden field.
* [/api/v1/lb-services/{id}/references](lb-services-id-references.md) - GET What this Load balancer service uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/lb-services/{id}/used-by](lb-services-id-used-by.md) - GET List the objects that reference this Load balancer service.
* [/api/v1/lb-services/{id}/uses](lb-services-id-uses.md) - GET List the objects this Load balancer service references.
* [/api/v1/lb-services/{id}](lb-services-id.md) - DELETE Delete a Load balancer service; GET Read a Load balancer service; PUT Replace a Load balancer service.
* [/api/v1/lb-services](lb-services.md) - GET List Load balancer service objects; POST Create a Load balancer service.
* [/api/v1/ldap-directories/{id}/effective](ldap-directories-id-effective.md) - GET The LDAP directory as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ldap-directories/{id}/references](ldap-directories-id-references.md) - GET What this LDAP directory uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ldap-directories/{id}/used-by](ldap-directories-id-used-by.md) - GET List the objects that reference this LDAP directory.
* [/api/v1/ldap-directories/{id}/uses](ldap-directories-id-uses.md) - GET List the objects this LDAP directory references.
* [/api/v1/ldap-directories/{id}](ldap-directories-id.md) - DELETE Delete a LDAP directory; GET Read a LDAP directory; PUT Replace a LDAP directory.
* [/api/v1/ldap-directories](ldap-directories.md) - GET List LDAP directory objects; POST Create a LDAP directory.
* [/api/v1/log-exports/{id}/effective](log-exports-id-effective.md) - GET The Log export as one site or node sees it, with the origin of every overridden field.
* [/api/v1/log-exports/{id}/references](log-exports-id-references.md) - GET What this Log export uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/log-exports/{id}/used-by](log-exports-id-used-by.md) - GET List the objects that reference this Log export.
* [/api/v1/log-exports/{id}/uses](log-exports-id-uses.md) - GET List the objects this Log export references.
* [/api/v1/log-exports/{id}](log-exports-id.md) - DELETE Delete a Log export; GET Read a Log export; PUT Replace a Log export.
* [/api/v1/log-exports](log-exports.md) - GET List Log export objects; POST Create a Log export.
* [/api/v1/logs/histogram](logs-histogram.md) - GET Counts of the records per ?step= (such as 10m), grouped ?by= action, proto, severity or source.
* [/api/v1/logs/stats](logs-stats.md) - GET What each category of the log store holds on this node: days, bytes, records written, dropped and waiting.
* [/api/v1/logs/top](logs-top.md) - GET The most frequent values of ?field= (src, dst, dport, sport, rule, action, proto, source, severity, in, out) among the records, ?n= of them (10).
* [/api/v1/logs](logs.md) - GET Log records of one category, newest first: ?limit= (200) and ?cursor= from the answer's next for the page after.
* [/api/v1/mdm-connections/{id}/effective](mdm-connections-id-effective.md) - GET The MDM connection as one site or node sees it, with the origin of every overridden field.
* [/api/v1/mdm-connections/{id}/references](mdm-connections-id-references.md) - GET What this MDM connection uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/mdm-connections/{id}/used-by](mdm-connections-id-used-by.md) - GET List the objects that reference this MDM connection.
* [/api/v1/mdm-connections/{id}/uses](mdm-connections-id-uses.md) - GET List the objects this MDM connection references.
* [/api/v1/mdm-connections/{id}](mdm-connections-id.md) - DELETE Delete a MDM connection; GET Read a MDM connection; PUT Replace a MDM connection.
* [/api/v1/mdm-connections](mdm-connections.md) - GET List MDM connection objects; POST Create a MDM connection.
* [/api/v1/me/access/approvals](me-access-approvals.md) - GET The pending requests the caller may decide, oldest first; never the caller's own, and none for a role that cannot approve.
* [/api/v1/me/access/grants/{id}/decision](me-access-grants-id-decision.md) - POST Approve or deny a pending grant from a paired phone: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over "testudo-mobile-decision\n<device_id>\n<grant_id>\n<decision>\n<time>", time in Unix seconds within two minutes of the server's clock; each signature is taken once.
* [/api/v1/me/access/grants/{id}/revoke](me-access-grants-id-revoke.md) - POST End a grant now: the caller's own, or any as an approver; its flows are cut.
* [/api/v1/me/access/grants](me-access-grants.md) - GET The caller's own grants, newest first.
* [/api/v1/me/access/requestable](me-access-requestable.md) - GET The resources an access policy lets the caller request, with the longest duration and whether approval and a second factor are needed.
* [/api/v1/me/access/requests](me-access-requests.md) - POST Request access to a resource; without approval the grant is active at once, otherwise it waits for an approver.
* [/api/v1/me/access/standing](me-access-standing.md) - GET The caller's standing access (ADR 0043): the resources policies let them reach without asking, with target, ports, policy and device or time conditions, and the grant in force that pauses it, if any (ADR 0045).
* [/api/v1/me/devices/current/activity](me-devices-current-activity.md) - DELETE End the calling phone's Live Activity registration; works with push off too; PUT Register the calling phone's Live Activity for one of its user's grants, with the activity's own APNs push token (hex).
* [/api/v1/me/devices/current/posture](me-devices-current-posture.md) - POST Report the calling device's posture: its OS and version, screen lock, encrypted storage and management, signed by the device key over testudo-mobile-posture, the device id, the unix time, os, os_version, screen_lock, disk_encrypted, managed (true or false) and app_version (empty when not sent), one per line, then mdm_serial on a line of its own when sent.
* [/api/v1/me/devices/current/push](me-devices-current-push.md) - DELETE End the calling phone's push registration; works with push off too; PUT Register the calling phone for push notices with its APNs device token (hex); the token is kept in the node's secret store, never in the model, logs or SQLite.
* [/api/v1/me/devices/current/vpn](me-devices-current-vpn.md) - DELETE Remove the calling phone's own VPN peer; works with VPN for phones off too; GET The calling phone's tunnel configuration: its own WireGuard peer, without any private key; PUT Register the calling phone's WireGuard public key: creates the phone's own peer (the phone's user's, removed when the phone is unpaired) on the tunnel for phones with a free address, or changes the key of the one it has.
* [/api/v1/me/devices/{id}](me-devices-id.md) - DELETE Unpair one of the caller's phones: the device object goes and its tokens end.
* [/api/v1/me/devices/pair](me-devices-pair.md) - POST A pairing code for a phone, good once for five minutes, from a signed-in console session; uri is what the console shows as a QR code (server, code, and the SHA-256 pins of the console's certificate chain).
* [/api/v1/me/devices](me-devices.md) - GET The caller's paired phones.
* [/api/v1/me/notices](me-notices.md) - GET What is new for the caller, newest first, from the last seven days: pending requests of others for an approver; granted, denied, waiting, paused (a device step no longer met), resumed, ending in ten minutes and ended for the caller's own grants; WARN and worse alerts of the node whose area the caller may view.
* [/api/v1/me/status](me-status.md) - GET The caller's status for the app's overview and widget: open and seen alerts of the areas they may view with the worst severity, their grants in force and the waiting ones, and requests for an approver.
* [/api/v1/me/stream](me-stream.md) - GET Server-sent events while the app is open: "status" (a my_status object) first and whenever it changes, "alert" (an alerts item) for each new alert the caller may see, and "end" when the session or device token ends; the app reconnects with a new token.
* [/api/v1/me](me.md) - GET The caller: name, source, permissions, whether they may request and approve access, their paired phones, the device of the token and their own grants.
* [/api/v1/middlewares/{id}/effective](middlewares-id-effective.md) - GET The Middleware as one site or node sees it, with the origin of every overridden field.
* [/api/v1/middlewares/{id}/references](middlewares-id-references.md) - GET What this Middleware uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/middlewares/{id}/used-by](middlewares-id-used-by.md) - GET List the objects that reference this Middleware.
* [/api/v1/middlewares/{id}/uses](middlewares-id-uses.md) - GET List the objects this Middleware references.
* [/api/v1/middlewares/{id}](middlewares-id.md) - DELETE Delete a Middleware; GET Read a Middleware; PUT Replace a Middleware.
* [/api/v1/middlewares](middlewares.md) - GET List Middleware objects; POST Create a Middleware.
* [/api/v1/mobile-devices/{id}/effective](mobile-devices-id-effective.md) - GET The Mobile device as one site or node sees it, with the origin of every overridden field.
* [/api/v1/mobile-devices/{id}/references](mobile-devices-id-references.md) - GET What this Mobile device uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/mobile-devices/{id}/used-by](mobile-devices-id-used-by.md) - GET List the objects that reference this Mobile device.
* [/api/v1/mobile-devices/{id}/uses](mobile-devices-id-uses.md) - GET List the objects this Mobile device references.
* [/api/v1/mobile-devices/{id}](mobile-devices-id.md) - DELETE Delete a Mobile device; GET Read a Mobile device; PUT Replace a Mobile device.
* [/api/v1/mobile-devices](mobile-devices.md) - GET List Mobile device objects; POST Create a Mobile device.
* [/api/v1/mobile/pair](mobile-pair.md) - POST A phone claims a pairing code with the public half of its device key (EC P-256, base64 of the SubjectPublicKeyInfo); no session needed, attempts are rate-limited.
* [/api/v1/mobile/token](mobile-token.md) - POST A device token for fifteen minutes: signature is base64 of the ASN.1 ECDSA signature (SHA-256) with the device key over "testudo-mobile-token\n<device_id>\n<time>", time in Unix seconds within two minutes of the server's clock; each signature is taken once.
* [/api/v1/nac/certificates/{serial}/revoke](nac-certificates-serial-revoke.md) - POST Revokes a certificate of Testudo's network access authority: refused at once during the handshake, and in the authority's CRL.
* [/api/v1/nac/certificates](nac-certificates.md) - POST Signs a client certificate request (PEM; the key stays on the device) with Testudo's network access authority for a year: the name is the request's CN unless cn is given; with endpoint the endpoint is bound to the certificate.
* [/api/v1/nac-endpoints/{id}/effective](nac-endpoints-id-effective.md) - GET The Endpoint as one site or node sees it, with the origin of every overridden field.
* [/api/v1/nac-endpoints/{id}/references](nac-endpoints-id-references.md) - GET What this Endpoint uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/nac-endpoints/{id}/used-by](nac-endpoints-id-used-by.md) - GET List the objects that reference this Endpoint.
* [/api/v1/nac-endpoints/{id}/uses](nac-endpoints-id-uses.md) - GET List the objects this Endpoint references.
* [/api/v1/nac-endpoints/{id}](nac-endpoints-id.md) - DELETE Delete a Endpoint; GET Read a Endpoint; PUT Replace a Endpoint.
* [/api/v1/nac-endpoints](nac-endpoints.md) - GET List Endpoint objects; POST Create a Endpoint.
* [/api/v1/nac/engine](nac-engine.md) - GET FreeRADIUS on this node: whether it is the build shipped with Testudo (and why not), its version, whether it runs, the HA role it follows, the fail mode, and the findings of the network access plan.
* [/api/v1/nac/enrolment-codes](nac-enrolment-codes.md) - POST Makes a one-time code with which a device enrols a client certificate for an endpoint over EST (POST /.well-known/est/simpleenroll, the code as the HTTP Basic password); shown once, valid valid_days (default 7, at most 30); with authority, an external authority's EST service signs.
* [/api/v1/nac/impact](nac-impact.md) - GET The sessions the model now in force answers differently from when they started (another role, or refused): what confirming the waiting change re-authenticates or disconnects; each with its MAC, the role it has and the one it would get.
* [/api/v1/nac-policies/{id}/effective](nac-policies-id-effective.md) - GET The Network access policy as one site or node sees it, with the origin of every overridden field.
* [/api/v1/nac-policies/{id}/references](nac-policies-id-references.md) - GET What this Network access policy uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/nac-policies/{id}/used-by](nac-policies-id-used-by.md) - GET List the objects that reference this Network access policy.
* [/api/v1/nac-policies/{id}/uses](nac-policies-id-uses.md) - GET List the objects this Network access policy references.
* [/api/v1/nac-policies/{id}](nac-policies-id.md) - DELETE Delete a Network access policy; GET Read a Network access policy; PUT Replace a Network access policy.
* [/api/v1/nac-policies](nac-policies.md) - GET List Network access policy objects; POST Create a Network access policy.
* [/api/v1/nac-roles/{id}/effective](nac-roles-id-effective.md) - GET The Access role as one site or node sees it, with the origin of every overridden field.
* [/api/v1/nac-roles/{id}/references](nac-roles-id-references.md) - GET What this Access role uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/nac-roles/{id}/used-by](nac-roles-id-used-by.md) - GET List the objects that reference this Access role.
* [/api/v1/nac-roles/{id}/uses](nac-roles-id-uses.md) - GET List the objects this Access role references.
* [/api/v1/nac-roles/{id}](nac-roles-id.md) - DELETE Delete a Access role; GET Read a Access role; PUT Replace a Access role.
* [/api/v1/nac-roles](nac-roles.md) - GET List Access role objects; POST Create a Access role.
* [/api/v1/nac-scopes/{id}/effective](nac-scopes-id-effective.md) - GET The Network access scope as one site or node sees it, with the origin of every overridden field.
* [/api/v1/nac-scopes/{id}/references](nac-scopes-id-references.md) - GET What this Network access scope uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/nac-scopes/{id}/used-by](nac-scopes-id-used-by.md) - GET List the objects that reference this Network access scope.
* [/api/v1/nac-scopes/{id}/uses](nac-scopes-id-uses.md) - GET List the objects this Network access scope references.
* [/api/v1/nac-scopes/{id}](nac-scopes-id.md) - DELETE Delete a Network access scope; GET Read a Network access scope; PUT Replace a Network access scope.
* [/api/v1/nac-scopes](nac-scopes.md) - GET List Network access scope objects; POST Create a Network access scope.
* [/api/v1/nac/sessions/{mac}/disconnect](nac-sessions-mac-disconnect.md) - POST Asks the switch or access point to end the endpoint's session, audited; the answer is the switch's.
* [/api/v1/nac/sessions/{mac}/reauthenticate](nac-sessions-mac-reauthenticate.md) - POST Asks the switch or access point to authenticate the endpoint's session again (a change of authorization, sent from the active node), audited; the answer is the switch's (acknowledged or refused).
* [/api/v1/nac/sessions](nac-sessions.md) - GET The network access sessions in force on this node, each with its request and its decision: role, VLAN, mode, scope, the policy that matched and every policy evaluated with its conditions (Why this role).
* [/api/v1/nac-settings/{id}/effective](nac-settings-id-effective.md) - GET The Network access settings as one site or node sees it, with the origin of every overridden field.
* [/api/v1/nac-settings/{id}/references](nac-settings-id-references.md) - GET What this Network access settings uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/nac-settings/{id}/used-by](nac-settings-id-used-by.md) - GET List the objects that reference this Network access settings.
* [/api/v1/nac-settings/{id}/uses](nac-settings-id-uses.md) - GET List the objects this Network access settings references.
* [/api/v1/nac-settings/{id}](nac-settings-id.md) - DELETE Delete a Network access settings; GET Read a Network access settings; PUT Replace a Network access settings.
* [/api/v1/nac-settings](nac-settings.md) - GET List Network access settings objects; POST Create a Network access settings.
* [/api/v1/nat-rules/{id}/effective](nat-rules-id-effective.md) - GET The NAT rule as one site or node sees it, with the origin of every overridden field.
* [/api/v1/nat-rules/{id}/references](nat-rules-id-references.md) - GET What this NAT rule uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/nat-rules/{id}/used-by](nat-rules-id-used-by.md) - GET List the objects that reference this NAT rule.
* [/api/v1/nat-rules/{id}/uses](nat-rules-id-uses.md) - GET List the objects this NAT rule references.
* [/api/v1/nat-rules/{id}](nat-rules-id.md) - DELETE Delete a NAT rule; GET Read a NAT rule; PUT Replace a NAT rule.
* [/api/v1/nat-rules](nat-rules.md) - GET List NAT rule objects; POST Create a NAT rule.
* [/api/v1/network-devices/{id}/effective](network-devices-id-effective.md) - GET The Network device as one site or node sees it, with the origin of every overridden field.
* [/api/v1/network-devices/{id}/references](network-devices-id-references.md) - GET What this Network device uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/network-devices/{id}/used-by](network-devices-id-used-by.md) - GET List the objects that reference this Network device.
* [/api/v1/network-devices/{id}/uses](network-devices-id-uses.md) - GET List the objects this Network device references.
* [/api/v1/network-devices/{id}](network-devices-id.md) - DELETE Delete a Network device; GET Read a Network device; PUT Replace a Network device.
* [/api/v1/network-devices](network-devices.md) - GET List Network device objects; POST Create a Network device.
* [/api/v1/node-settings/{id}/effective](node-settings-id-effective.md) - GET The Node settings as one site or node sees it, with the origin of every overridden field.
* [/api/v1/node-settings/{id}/references](node-settings-id-references.md) - GET What this Node settings uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/node-settings/{id}/used-by](node-settings-id-used-by.md) - GET List the objects that reference this Node settings.
* [/api/v1/node-settings/{id}/uses](node-settings-id-uses.md) - GET List the objects this Node settings references.
* [/api/v1/node-settings/{id}](node-settings-id.md) - DELETE Delete a Node settings; GET Read a Node settings; PUT Replace a Node settings.
* [/api/v1/node-settings](node-settings.md) - GET List Node settings objects; POST Create a Node settings.
* [/api/v1/ntp-services/{id}/effective](ntp-services-id-effective.md) - GET The NTP service as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ntp-services/{id}/references](ntp-services-id-references.md) - GET What this NTP service uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ntp-services/{id}/used-by](ntp-services-id-used-by.md) - GET List the objects that reference this NTP service.
* [/api/v1/ntp-services/{id}/uses](ntp-services-id-uses.md) - GET List the objects this NTP service references.
* [/api/v1/ntp-services/{id}](ntp-services-id.md) - DELETE Delete a NTP service; GET Read a NTP service; PUT Replace a NTP service.
* [/api/v1/ntp-services](ntp-services.md) - GET List NTP service objects; POST Create a NTP service.
* [/api/v1/oidc/client-secret](oidc-client-secret.md) - POST Store the identity provider's client secret on the node; returns the entry name for the provider object.
* [/api/v1/oidc-providers/{id}/effective](oidc-providers-id-effective.md) - GET The OIDC provider as one site or node sees it, with the origin of every overridden field.
* [/api/v1/oidc-providers/{id}/references](oidc-providers-id-references.md) - GET What this OIDC provider uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/oidc-providers/{id}/used-by](oidc-providers-id-used-by.md) - GET List the objects that reference this OIDC provider.
* [/api/v1/oidc-providers/{id}/uses](oidc-providers-id-uses.md) - GET List the objects this OIDC provider references.
* [/api/v1/oidc-providers/{id}](oidc-providers-id.md) - DELETE Delete a OIDC provider; GET Read a OIDC provider; PUT Replace a OIDC provider.
* [/api/v1/oidc-providers](oidc-providers.md) - GET List OIDC provider objects; POST Create a OIDC provider.
* [/api/v1/ospf-areas/{id}/effective](ospf-areas-id-effective.md) - GET The OSPF area as one site or node sees it, with the origin of every overridden field.
* [/api/v1/ospf-areas/{id}/references](ospf-areas-id-references.md) - GET What this OSPF area uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/ospf-areas/{id}/used-by](ospf-areas-id-used-by.md) - GET List the objects that reference this OSPF area.
* [/api/v1/ospf-areas/{id}/uses](ospf-areas-id-uses.md) - GET List the objects this OSPF area references.
* [/api/v1/ospf-areas/{id}](ospf-areas-id.md) - DELETE Delete a OSPF area; GET Read a OSPF area; PUT Replace a OSPF area.
* [/api/v1/ospf-areas](ospf-areas.md) - GET List OSPF area objects; POST Create a OSPF area.
* [/api/v1/overviews/{area}](overviews-area.md) - GET One area's overview: its attention line, figures and panels, for the caller's view of the area.
* [/api/v1/overviews](overviews.md) - GET The overviews the caller may open (the same check as each overview's own route).
* [/api/v1/path-policies/{id}/effective](path-policies-id-effective.md) - GET The Path policy as one site or node sees it, with the origin of every overridden field.
* [/api/v1/path-policies/{id}/references](path-policies-id-references.md) - GET What this Path policy uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/path-policies/{id}/used-by](path-policies-id-used-by.md) - GET List the objects that reference this Path policy.
* [/api/v1/path-policies/{id}/uses](path-policies-id-uses.md) - GET List the objects this Path policy references.
* [/api/v1/path-policies/{id}](path-policies-id.md) - DELETE Delete a Path policy; GET Read a Path policy; PUT Replace a Path policy.
* [/api/v1/path-policies](path-policies.md) - GET List Path policy objects; POST Create a Path policy.
* [/api/v1/pki/ca](pki-ca.md) - GET The internal authority's certificate in PEM, for clients to trust.
* [/api/v1/pki/import](pki-import.md) - POST Store the private key of a certificate issued elsewhere, after checking that it belongs to the certificate; the key is never returned.
* [/api/v1/pki/issue](pki-issue.md) - POST Issue a certificate from the internal authority; the key stays in the node's secret store and the answer holds the fields of a certificate object.
* [/api/v1/plan](plan.md) - POST Combined diff and rendered output of several change sets, without committing.
* [/api/v1/policy-lookup](policy-lookup.md) - GET Which filter rule a new connection meets first, from the model, with the rules before it that may match and a destination NAT it meets.
* [/api/v1/policy-routes/{id}/effective](policy-routes-id-effective.md) - GET The Policy route as one site or node sees it, with the origin of every overridden field.
* [/api/v1/policy-routes/{id}/references](policy-routes-id-references.md) - GET What this Policy route uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/policy-routes/{id}/used-by](policy-routes-id-used-by.md) - GET List the objects that reference this Policy route.
* [/api/v1/policy-routes/{id}/uses](policy-routes-id-uses.md) - GET List the objects this Policy route references.
* [/api/v1/policy-routes/{id}](policy-routes-id.md) - DELETE Delete a Policy route; GET Read a Policy route; PUT Replace a Policy route.
* [/api/v1/policy-routes](policy-routes.md) - GET List Policy route objects; POST Create a Policy route.
* [/api/v1/policy-set-instances/{id}/detach](policy-set-instances-id-detach.md) - POST A change set that keeps a placement's rules as ordinary rules and removes the placement.
* [/api/v1/policy-set-instances/{id}/effective](policy-set-instances-id-effective.md) - GET The Policy set instance as one site or node sees it, with the origin of every overridden field.
* [/api/v1/policy-set-instances/{id}/references](policy-set-instances-id-references.md) - GET What this Policy set instance uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/policy-set-instances/{id}/sync](policy-set-instances-id-sync.md) - POST The changes that make the rules of one placement what its set says, as a change set to review and apply.
* [/api/v1/policy-set-instances/{id}/used-by](policy-set-instances-id-used-by.md) - GET List the objects that reference this Policy set instance.
* [/api/v1/policy-set-instances/{id}/uses](policy-set-instances-id-uses.md) - GET List the objects this Policy set instance references.
* [/api/v1/policy-set-instances/{id}](policy-set-instances-id.md) - DELETE Delete a Policy set instance; GET Read a Policy set instance; PUT Replace a Policy set instance.
* [/api/v1/policy-set-instances](policy-set-instances.md) - GET List Policy set instance objects; POST Create a Policy set instance.
* [/api/v1/policy-sets/{id}/effective](policy-sets-id-effective.md) - GET The Policy set as one site or node sees it, with the origin of every overridden field.
* [/api/v1/policy-sets/{id}/references](policy-sets-id-references.md) - GET What this Policy set uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/policy-sets/{id}/sync](policy-sets-id-sync.md) - POST The changes that make the rules of every placement of a policy set what the set says, as a change set to review and apply; nothing is applied.
* [/api/v1/policy-sets/{id}/used-by](policy-sets-id-used-by.md) - GET List the objects that reference this Policy set.
* [/api/v1/policy-sets/{id}/uses](policy-sets-id-uses.md) - GET List the objects this Policy set references.
* [/api/v1/policy-sets/{id}](policy-sets-id.md) - DELETE Delete a Policy set; GET Read a Policy set; PUT Replace a Policy set.
* [/api/v1/policy-sets](policy-sets.md) - GET List Policy set objects; POST Create a Policy set.
* [/api/v1/pppoe/{id}/effective](pppoe-id-effective.md) - GET The PPPoE link as one site or node sees it, with the origin of every overridden field.
* [/api/v1/pppoe/{id}/references](pppoe-id-references.md) - GET What this PPPoE link uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/pppoe/{id}/used-by](pppoe-id-used-by.md) - GET List the objects that reference this PPPoE link.
* [/api/v1/pppoe/{id}/uses](pppoe-id-uses.md) - GET List the objects this PPPoE link references.
* [/api/v1/pppoe/{id}](pppoe-id.md) - DELETE Delete a PPPoE link; GET Read a PPPoE link; PUT Replace a PPPoE link.
* [/api/v1/pppoe](pppoe.md) - GET List PPPoE link objects; POST Create a PPPoE link.
* [/api/v1/preferences/{key}](preferences-key.md) - DELETE Remove one of the caller's console preferences; GET One of the caller's console preferences; PUT Store one of the caller's console preferences (any JSON value, at most 16 KiB); it is not part of the model.
* [/api/v1/preferences](preferences.md) - GET The caller's console preferences (table columns, filters, dashboard layout), by key.
* [/api/v1/radius-accounting/{id}/effective](radius-accounting-id-effective.md) - GET The RADIUS accounting as one site or node sees it, with the origin of every overridden field.
* [/api/v1/radius-accounting/{id}/references](radius-accounting-id-references.md) - GET What this RADIUS accounting uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/radius-accounting/{id}/used-by](radius-accounting-id-used-by.md) - GET List the objects that reference this RADIUS accounting.
* [/api/v1/radius-accounting/{id}/uses](radius-accounting-id-uses.md) - GET List the objects this RADIUS accounting references.
* [/api/v1/radius-accounting/{id}](radius-accounting-id.md) - DELETE Delete a RADIUS accounting; GET Read a RADIUS accounting; PUT Replace a RADIUS accounting (deprecated: every new or changed object is refused; use radius_client (accounting_only)).
* [/api/v1/radius-accounting](radius-accounting.md) - GET List RADIUS accounting objects; POST Create a RADIUS accounting (deprecated: every new or changed object is refused; use radius_client (accounting_only)).
* [/api/v1/radius-clients/{id}/effective](radius-clients-id-effective.md) - GET The RADIUS client as one site or node sees it, with the origin of every overridden field.
* [/api/v1/radius-clients/{id}/references](radius-clients-id-references.md) - GET What this RADIUS client uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/radius-clients/{id}/used-by](radius-clients-id-used-by.md) - GET List the objects that reference this RADIUS client.
* [/api/v1/radius-clients/{id}/uses](radius-clients-id-uses.md) - GET List the objects this RADIUS client references.
* [/api/v1/radius-clients/{id}](radius-clients-id.md) - DELETE Delete a RADIUS client; GET Read a RADIUS client; PUT Replace a RADIUS client.
* [/api/v1/radius-clients](radius-clients.md) - GET List RADIUS client objects; POST Create a RADIUS client.
* [/api/v1/radius-servers/{id}/effective](radius-servers-id-effective.md) - GET The RADIUS server as one site or node sees it, with the origin of every overridden field.
* [/api/v1/radius-servers/{id}/references](radius-servers-id-references.md) - GET What this RADIUS server uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/radius-servers/{id}/used-by](radius-servers-id-used-by.md) - GET List the objects that reference this RADIUS server.
* [/api/v1/radius-servers/{id}/uses](radius-servers-id-uses.md) - GET List the objects this RADIUS server references.
* [/api/v1/radius-servers/{id}](radius-servers-id.md) - DELETE Delete a RADIUS server; GET Read a RADIUS server; PUT Replace a RADIUS server.
* [/api/v1/radius-servers](radius-servers.md) - GET List RADIUS server objects; POST Create a RADIUS server.
* [/api/v1/remote-gateways/{id}/effective](remote-gateways-id-effective.md) - GET The Remote gateway as one site or node sees it, with the origin of every overridden field.
* [/api/v1/remote-gateways/{id}/references](remote-gateways-id-references.md) - GET What this Remote gateway uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/remote-gateways/{id}/used-by](remote-gateways-id-used-by.md) - GET List the objects that reference this Remote gateway.
* [/api/v1/remote-gateways/{id}/uses](remote-gateways-id-uses.md) - GET List the objects this Remote gateway references.
* [/api/v1/remote-gateways/{id}](remote-gateways-id.md) - DELETE Delete a Remote gateway; GET Read a Remote gateway; PUT Replace a Remote gateway.
* [/api/v1/remote-gateways](remote-gateways.md) - GET List Remote gateway objects; POST Create a Remote gateway.
* [/api/v1/roles/{id}/effective](roles-id-effective.md) - GET The Role as one site or node sees it, with the origin of every overridden field.
* [/api/v1/roles/{id}/references](roles-id-references.md) - GET What this Role uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/roles/{id}/used-by](roles-id-used-by.md) - GET List the objects that reference this Role.
* [/api/v1/roles/{id}/uses](roles-id-uses.md) - GET List the objects this Role references.
* [/api/v1/roles/{id}](roles-id.md) - DELETE Delete a Role; GET Read a Role; PUT Replace a Role.
* [/api/v1/roles](roles.md) - GET List Role objects; POST Create a Role.
* [/api/v1/rollout-policies/{id}/effective](rollout-policies-id-effective.md) - GET The Rollout policy as one site or node sees it, with the origin of every overridden field.
* [/api/v1/rollout-policies/{id}/references](rollout-policies-id-references.md) - GET What this Rollout policy uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/rollout-policies/{id}/used-by](rollout-policies-id-used-by.md) - GET List the objects that reference this Rollout policy.
* [/api/v1/rollout-policies/{id}/uses](rollout-policies-id-uses.md) - GET List the objects this Rollout policy references.
* [/api/v1/rollout-policies/{id}](rollout-policies-id.md) - DELETE Delete a Rollout policy; GET Read a Rollout policy; PUT Replace a Rollout policy.
* [/api/v1/rollout-policies](rollout-policies.md) - GET List Rollout policy objects; POST Create a Rollout policy.
* [/api/v1/router-adverts/{id}/effective](router-adverts-id-effective.md) - GET The Router advertisement as one site or node sees it, with the origin of every overridden field.
* [/api/v1/router-adverts/{id}/references](router-adverts-id-references.md) - GET What this Router advertisement uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/router-adverts/{id}/used-by](router-adverts-id-used-by.md) - GET List the objects that reference this Router advertisement.
* [/api/v1/router-adverts/{id}/uses](router-adverts-id-uses.md) - GET List the objects this Router advertisement references.
* [/api/v1/router-adverts/{id}](router-adverts-id.md) - DELETE Delete a Router advertisement; GET Read a Router advertisement; PUT Replace a Router advertisement.
* [/api/v1/router-adverts](router-adverts.md) - GET List Router advertisement objects; POST Create a Router advertisement.
* [/api/v1/routes/{id}/effective](routes-id-effective.md) - GET The Static route as one site or node sees it, with the origin of every overridden field.
* [/api/v1/routes/{id}/references](routes-id-references.md) - GET What this Static route uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/routes/{id}/used-by](routes-id-used-by.md) - GET List the objects that reference this Static route.
* [/api/v1/routes/{id}/uses](routes-id-uses.md) - GET List the objects this Static route references.
* [/api/v1/routes/{id}](routes-id.md) - DELETE Delete a Static route; GET Read a Static route; PUT Replace a Static route.
* [/api/v1/routes](routes.md) - GET List Static route objects; POST Create a Static route.
* [/api/v1/rule-impact](rule-impact.md) - POST A filter rule as an editor holds it against the connections of the last 24 hours: how many it meets as saved, would still meet, would newly meet, and where the others would go; nothing is committed.
* [/api/v1/rulebase](rulebase.md) - GET Every rule that decides traffic on this node, in the order the kernel evaluates it: the firewall defaults, the filter rules and what other objects add, each with its owner, its place around the filter rules and, when the kernel holds exactly this table, its counter.
* [/api/v1/runtime](runtime.md) - GET What the model's objects do in the running system: packet-filter path, per-object counters, state of run-time aliases.
* [/api/v1/saml-providers/{id}/effective](saml-providers-id-effective.md) - GET The SAML identity provider as one site or node sees it, with the origin of every overridden field.
* [/api/v1/saml-providers/{id}/references](saml-providers-id-references.md) - GET What this SAML identity provider uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/saml-providers/{id}/used-by](saml-providers-id-used-by.md) - GET List the objects that reference this SAML identity provider.
* [/api/v1/saml-providers/{id}/uses](saml-providers-id-uses.md) - GET List the objects this SAML identity provider references.
* [/api/v1/saml-providers/{id}](saml-providers-id.md) - DELETE Delete a SAML identity provider; GET Read a SAML identity provider; PUT Replace a SAML identity provider.
* [/api/v1/saml-providers](saml-providers.md) - GET List SAML identity provider objects; POST Create a SAML identity provider.
* [/api/v1/scan-profiles](scan-profiles.md) - GET The scan profiles (fixed nmap arguments) and whether nmap is installed on this node.
* [/api/v1/scan-schedules/{id}/effective](scan-schedules-id-effective.md) - GET The Scan schedule as one site or node sees it, with the origin of every overridden field.
* [/api/v1/scan-schedules/{id}/references](scan-schedules-id-references.md) - GET What this Scan schedule uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/scan-schedules/{id}/used-by](scan-schedules-id-used-by.md) - GET List the objects that reference this Scan schedule.
* [/api/v1/scan-schedules/{id}/uses](scan-schedules-id-uses.md) - GET List the objects this Scan schedule references.
* [/api/v1/scan-schedules/{id}](scan-schedules-id.md) - DELETE Delete a Scan schedule; GET Read a Scan schedule; PUT Replace a Scan schedule.
* [/api/v1/scan-schedules](scan-schedules.md) - GET List Scan schedule objects; POST Create a Scan schedule.
* [/api/v1/scans/{id}](scans-id.md) - DELETE Stop a running scan; GET A scan and its hosts: new, changed or the same against the scan before of the same target (or the scan ?against= names), the hosts gone, and the model's host of each address.
* [/api/v1/scans](scans.md) - GET The scans of the last 30 days on this node, newest first; with ?address= the scans that found that address and what each saw there; POST Start a scan of an address or a network (at most a /16; IPv6 a /112) with a profile; it runs as a job.
* [/api/v1/schema/openapi.json](schema-openapi.json.md) - GET This document.
* [/api/v1/schema/perm.json](schema-perm.json.md) - GET The permission catalogue: resources, actions, field groups, scopes.
* [/api/v1/schema/ui.json](schema-ui.json.md) - GET Form descriptions for every kind.
* [/api/v1/search](search.md) - GET Objects for the console's picker and palette: names, descriptions and identifying values; an address finds the networks around it, a network the objects in it; a typed literal comes back in canonical form.
* [/api/v1/service-groups/{id}/effective](service-groups-id-effective.md) - GET The Service group as one site or node sees it, with the origin of every overridden field.
* [/api/v1/service-groups/{id}/references](service-groups-id-references.md) - GET What this Service group uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/service-groups/{id}/used-by](service-groups-id-used-by.md) - GET List the objects that reference this Service group.
* [/api/v1/service-groups/{id}/uses](service-groups-id-uses.md) - GET List the objects this Service group references.
* [/api/v1/service-groups/{id}](service-groups-id.md) - DELETE Delete a Service group; GET Read a Service group; PUT Replace a Service group.
* [/api/v1/service-groups](service-groups.md) - GET List Service group objects; POST Create a Service group.
* [/api/v1/services/catalog](services-catalog.md) - GET The built-in service names by protocol and port, read-only.
* [/api/v1/services/{id}/effective](services-id-effective.md) - GET The Service as one site or node sees it, with the origin of every overridden field.
* [/api/v1/services/{id}/references](services-id-references.md) - GET What this Service uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/services/{id}/used-by](services-id-used-by.md) - GET List the objects that reference this Service.
* [/api/v1/services/{id}/uses](services-id-uses.md) - GET List the objects this Service references.
* [/api/v1/services/{id}](services-id.md) - DELETE Delete a Service; GET Read a Service; PUT Replace a Service.
* [/api/v1/services](services.md) - GET List Service objects; POST Create a Service.
* [/api/v1/settings/effective/test](settings-effective-test.md) - POST Resolve a name through this node's resolver and read its clock's offset against the first time source.
* [/api/v1/settings/effective](settings-effective.md) - GET The DNS servers, search domains, time sources, time zone and DHCP defaults in effect on this node, each with where it comes from.
* [/api/v1/sign-in-settings/{id}/effective](sign-in-settings-id-effective.md) - GET The Sign-in settings as one site or node sees it, with the origin of every overridden field.
* [/api/v1/sign-in-settings/{id}/references](sign-in-settings-id-references.md) - GET What this Sign-in settings uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/sign-in-settings/{id}/used-by](sign-in-settings-id-used-by.md) - GET List the objects that reference this Sign-in settings.
* [/api/v1/sign-in-settings/{id}/uses](sign-in-settings-id-uses.md) - GET List the objects this Sign-in settings references.
* [/api/v1/sign-in-settings/{id}](sign-in-settings-id.md) - DELETE Delete a Sign-in settings; GET Read a Sign-in settings; PUT Replace a Sign-in settings.
* [/api/v1/sign-in-settings](sign-in-settings.md) - GET List Sign-in settings objects; POST Create a Sign-in settings.
* [/api/v1/sites/{id}/effective](sites-id-effective.md) - GET The Site as one site or node sees it, with the origin of every overridden field.
* [/api/v1/sites/{id}/references](sites-id-references.md) - GET What this Site uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/sites/{id}/used-by](sites-id-used-by.md) - GET List the objects that reference this Site.
* [/api/v1/sites/{id}/uses](sites-id-uses.md) - GET List the objects this Site references.
* [/api/v1/sites/{id}](sites-id.md) - DELETE Delete a Site; GET Read a Site; PUT Replace a Site.
* [/api/v1/sites](sites.md) - GET List Site objects; POST Create a Site.
* [/api/v1/snmp-agents/{id}/effective](snmp-agents-id-effective.md) - GET The SNMP agent as one site or node sees it, with the origin of every overridden field.
* [/api/v1/snmp-agents/{id}/references](snmp-agents-id-references.md) - GET What this SNMP agent uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/snmp-agents/{id}/used-by](snmp-agents-id-used-by.md) - GET List the objects that reference this SNMP agent.
* [/api/v1/snmp-agents/{id}/uses](snmp-agents-id-uses.md) - GET List the objects this SNMP agent references.
* [/api/v1/snmp-agents/{id}](snmp-agents-id.md) - DELETE Delete a SNMP agent; GET Read a SNMP agent; PUT Replace a SNMP agent.
* [/api/v1/snmp-agents](snmp-agents.md) - GET List SNMP agent objects; POST Create a SNMP agent.
* [/api/v1/snmp-profiles/{id}/effective](snmp-profiles-id-effective.md) - GET The SNMP profile as one site or node sees it, with the origin of every overridden field.
* [/api/v1/snmp-profiles/{id}/references](snmp-profiles-id-references.md) - GET What this SNMP profile uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/snmp-profiles/{id}/used-by](snmp-profiles-id-used-by.md) - GET List the objects that reference this SNMP profile.
* [/api/v1/snmp-profiles/{id}/uses](snmp-profiles-id-uses.md) - GET List the objects this SNMP profile references.
* [/api/v1/snmp-profiles/{id}](snmp-profiles-id.md) - DELETE Delete a SNMP profile; GET Read a SNMP profile; PUT Replace a SNMP profile.
* [/api/v1/snmp-profiles](snmp-profiles.md) - GET List SNMP profile objects; POST Create a SNMP profile.
* [/api/v1/snmp-users/{id}/effective](snmp-users-id-effective.md) - GET The SNMP user as one site or node sees it, with the origin of every overridden field.
* [/api/v1/snmp-users/{id}/references](snmp-users-id-references.md) - GET What this SNMP user uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/snmp-users/{id}/used-by](snmp-users-id-used-by.md) - GET List the objects that reference this SNMP user.
* [/api/v1/snmp-users/{id}/uses](snmp-users-id-uses.md) - GET List the objects this SNMP user references.
* [/api/v1/snmp-users/{id}](snmp-users-id.md) - DELETE Delete a SNMP user; GET Read a SNMP user; PUT Replace a SNMP user.
* [/api/v1/snmp-users](snmp-users.md) - GET List SNMP user objects; POST Create a SNMP user.
* [/api/v1/spiffe-settings/{id}/effective](spiffe-settings-id-effective.md) - GET The SPIFFE settings as one site or node sees it, with the origin of every overridden field.
* [/api/v1/spiffe-settings/{id}/references](spiffe-settings-id-references.md) - GET What this SPIFFE settings uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/spiffe-settings/{id}/used-by](spiffe-settings-id-used-by.md) - GET List the objects that reference this SPIFFE settings.
* [/api/v1/spiffe-settings/{id}/uses](spiffe-settings-id-uses.md) - GET List the objects this SPIFFE settings references.
* [/api/v1/spiffe-settings/{id}](spiffe-settings-id.md) - DELETE Delete a SPIFFE settings; GET Read a SPIFFE settings; PUT Replace a SPIFFE settings.
* [/api/v1/spiffe-settings](spiffe-settings.md) - GET List SPIFFE settings objects; POST Create a SPIFFE settings.
* [/api/v1/tacacs-servers/{id}/effective](tacacs-servers-id-effective.md) - GET The TACACS+ server as one site or node sees it, with the origin of every overridden field.
* [/api/v1/tacacs-servers/{id}/references](tacacs-servers-id-references.md) - GET What this TACACS+ server uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/tacacs-servers/{id}/used-by](tacacs-servers-id-used-by.md) - GET List the objects that reference this TACACS+ server.
* [/api/v1/tacacs-servers/{id}/uses](tacacs-servers-id-uses.md) - GET List the objects this TACACS+ server references.
* [/api/v1/tacacs-servers/{id}](tacacs-servers-id.md) - DELETE Delete a TACACS+ server; GET Read a TACACS+ server; PUT Replace a TACACS+ server.
* [/api/v1/tacacs-servers](tacacs-servers.md) - GET List TACACS+ server objects; POST Create a TACACS+ server.
* [/api/v1/tokens](tokens.md) - POST Create an API token for the caller with some of the caller's own permissions; the token is returned this one time.
* [/api/v1/topology](topology.md) - GET The topology's graph of a view, built from the model and what this node observes: nodes with their semantic rank (Logical: WAN, firewalls, zones; Physical: firewall, core, distribution, access, edge; Sites), their group (HA pair, zone, building, floor, site), state with why and counts; edges with both ends and ports, state, throughput and speed; the problems; laid out by the browser.
* [/api/v1/update-policies/{id}/effective](update-policies-id-effective.md) - GET The Update policy as one site or node sees it, with the origin of every overridden field.
* [/api/v1/update-policies/{id}/references](update-policies-id-references.md) - GET What this Update policy uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/update-policies/{id}/used-by](update-policies-id-used-by.md) - GET List the objects that reference this Update policy.
* [/api/v1/update-policies/{id}/uses](update-policies-id-uses.md) - GET List the objects this Update policy references.
* [/api/v1/update-policies/{id}](update-policies-id.md) - DELETE Delete a Update policy; GET Read a Update policy; PUT Replace a Update policy.
* [/api/v1/update-policies](update-policies.md) - GET List Update policy objects; POST Create a Update policy.
* [/api/v1/users/{id}/credentials](users-id-credentials.md) - GET Whether a local user has a password and a second factor.
* [/api/v1/users/{id}/effective](users-id-effective.md) - GET The User as one site or node sees it, with the origin of every overridden field.
* [/api/v1/users/{id}/password](users-id-password.md) - POST Set a local user's password (at least 10 characters); kept as a bcrypt hash in the replicated secret store.
* [/api/v1/users/{id}/references](users-id-references.md) - GET What this User uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/users/{id}/rights](users-id-rights.md) - GET What a user may do: permissions, rights per kind and, with resource and action, one decision.
* [/api/v1/users/{id}/totp](users-id-totp.md) - DELETE Remove a local user's second factor; POST Give a local user a new second factor; the otpauth URI is returned once.
* [/api/v1/users/{id}/used-by](users-id-used-by.md) - GET List the objects that reference this User.
* [/api/v1/users/{id}/uses](users-id-uses.md) - GET List the objects this User references.
* [/api/v1/users/{id}](users-id.md) - DELETE Delete a User; GET Read a User; PUT Replace a User.
* [/api/v1/users](users.md) - GET List User objects; POST Create a User.
* [/api/v1/vlans/{id}/effective](vlans-id-effective.md) - GET The VLAN as one site or node sees it, with the origin of every overridden field.
* [/api/v1/vlans/{id}/references](vlans-id-references.md) - GET What this VLAN uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/vlans/{id}/used-by](vlans-id-used-by.md) - GET List the objects that reference this VLAN.
* [/api/v1/vlans/{id}/uses](vlans-id-uses.md) - GET List the objects this VLAN references.
* [/api/v1/vlans/{id}](vlans-id.md) - DELETE Delete a VLAN; GET Read a VLAN; PUT Replace a VLAN.
* [/api/v1/vlans](vlans.md) - GET List VLAN objects; POST Create a VLAN.
* [/api/v1/voucher-batches/{id}/codes](voucher-batches-id-codes.md) - GET A voucher batch's codes with their first use, for printing; needs access:write.
* [/api/v1/voucher-batches/{id}/effective](voucher-batches-id-effective.md) - GET The Guest vouchers as one site or node sees it, with the origin of every overridden field.
* [/api/v1/voucher-batches/{id}/references](voucher-batches-id-references.md) - GET What this Guest vouchers uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/voucher-batches/{id}/used-by](voucher-batches-id-used-by.md) - GET List the objects that reference this Guest vouchers.
* [/api/v1/voucher-batches/{id}/uses](voucher-batches-id-uses.md) - GET List the objects this Guest vouchers references.
* [/api/v1/voucher-batches/{id}](voucher-batches-id.md) - DELETE Delete a Guest vouchers; GET Read a Guest vouchers; PUT Replace a Guest vouchers.
* [/api/v1/voucher-batches](voucher-batches.md) - GET List Guest vouchers objects; POST Create a Guest vouchers.
* [/api/v1/vrfs/{id}/effective](vrfs-id-effective.md) - GET The VRF as one site or node sees it, with the origin of every overridden field.
* [/api/v1/vrfs/{id}/references](vrfs-id-references.md) - GET What this VRF uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/vrfs/{id}/used-by](vrfs-id-used-by.md) - GET List the objects that reference this VRF.
* [/api/v1/vrfs/{id}/uses](vrfs-id-uses.md) - GET List the objects this VRF references.
* [/api/v1/vrfs/{id}](vrfs-id.md) - DELETE Delete a VRF; GET Read a VRF; PUT Replace a VRF.
* [/api/v1/vrfs](vrfs.md) - GET List VRF objects; POST Create a VRF.
* [/api/v1/wall-displays/{id}/effective](wall-displays-id-effective.md) - GET The Wall display as one site or node sees it, with the origin of every overridden field.
* [/api/v1/wall-displays/{id}/references](wall-displays-id-references.md) - GET What this Wall display uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/wall-displays/{id}/used-by](wall-displays-id-used-by.md) - GET List the objects that reference this Wall display.
* [/api/v1/wall-displays/{id}/uses](wall-displays-id-uses.md) - GET List the objects this Wall display references.
* [/api/v1/wall-displays/{id}](wall-displays-id.md) - DELETE Delete a Wall display; GET Read a Wall display; PUT Replace a Wall display.
* [/api/v1/wall-displays](wall-displays.md) - GET List Wall display objects; POST Create a Wall display.
* [/api/v1/wg/client-keypair](wg-client-keypair.md) - POST Create a key pair for a client device; nothing is stored.
* [/api/v1/wg-peers/{id}/client-config](wg-peers-id-client-config.md) - GET A peer's client configuration, with placeholders where its two secrets go.
* [/api/v1/wg-peers/{id}/effective](wg-peers-id-effective.md) - GET The WireGuard peer as one site or node sees it, with the origin of every overridden field.
* [/api/v1/wg-peers/{id}/references](wg-peers-id-references.md) - GET What this WireGuard peer uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/wg-peers/{id}/used-by](wg-peers-id-used-by.md) - GET List the objects that reference this WireGuard peer.
* [/api/v1/wg-peers/{id}/uses](wg-peers-id-uses.md) - GET List the objects this WireGuard peer references.
* [/api/v1/wg-peers/{id}](wg-peers-id.md) - DELETE Delete a WireGuard peer; GET Read a WireGuard peer; PUT Replace a WireGuard peer.
* [/api/v1/wg-peers](wg-peers.md) - GET List WireGuard peer objects; POST Create a WireGuard peer.
* [/api/v1/wg/preshared-key](wg-preshared-key.md) - POST Create a preshared key in the node's secret store; the key is returned this one time.
* [/api/v1/wg/tunnel-key](wg-tunnel-key.md) - POST Create a tunnel's private key in the node's secret store; returns the entry name and the public key.
* [/api/v1/wg-tunnels/{id}/effective](wg-tunnels-id-effective.md) - GET The WireGuard tunnel as one site or node sees it, with the origin of every overridden field.
* [/api/v1/wg-tunnels/{id}/references](wg-tunnels-id-references.md) - GET What this WireGuard tunnel uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/wg-tunnels/{id}/used-by](wg-tunnels-id-used-by.md) - GET List the objects that reference this WireGuard tunnel.
* [/api/v1/wg-tunnels/{id}/uses](wg-tunnels-id-uses.md) - GET List the objects this WireGuard tunnel references.
* [/api/v1/wg-tunnels/{id}](wg-tunnels-id.md) - DELETE Delete a WireGuard tunnel; GET Read a WireGuard tunnel; PUT Replace a WireGuard tunnel.
* [/api/v1/wg-tunnels](wg-tunnels.md) - GET List WireGuard tunnel objects; POST Create a WireGuard tunnel.
* [/api/v1/whoami](whoami.md) - GET The caller and their permissions.
* [/api/v1/wifi-networks/{id}/apple-profile](wifi-networks-id-apple-profile.md) - GET An Enterprise Wi-Fi network's configuration profile for Apple devices: EAP-TTLS with PAP inside and the RADIUS server's names and authority; it holds no secret.
* [/api/v1/wifi-networks/{id}/effective](wifi-networks-id-effective.md) - GET The Wi-Fi network as one site or node sees it, with the origin of every overridden field.
* [/api/v1/wifi-networks/{id}/references](wifi-networks-id-references.md) - GET What this Wi-Fi network uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/wifi-networks/{id}/used-by](wifi-networks-id-used-by.md) - GET List the objects that reference this Wi-Fi network.
* [/api/v1/wifi-networks/{id}/uses](wifi-networks-id-uses.md) - GET List the objects this Wi-Fi network references.
* [/api/v1/wifi-networks/{id}](wifi-networks-id.md) - DELETE Delete a Wi-Fi network; GET Read a Wi-Fi network; PUT Replace a Wi-Fi network.
* [/api/v1/wifi-networks](wifi-networks.md) - GET List Wi-Fi network objects; POST Create a Wi-Fi network.
* [/api/v1/wifi-radios/{id}/effective](wifi-radios-id-effective.md) - GET The Wi-Fi radio as one site or node sees it, with the origin of every overridden field.
* [/api/v1/wifi-radios/{id}/references](wifi-radios-id-references.md) - GET What this Wi-Fi radio uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/wifi-radios/{id}/used-by](wifi-radios-id-used-by.md) - GET List the objects that reference this Wi-Fi radio.
* [/api/v1/wifi-radios/{id}/uses](wifi-radios-id-uses.md) - GET List the objects this Wi-Fi radio references.
* [/api/v1/wifi-radios/{id}](wifi-radios-id.md) - DELETE Delete a Wi-Fi radio; GET Read a Wi-Fi radio; PUT Replace a Wi-Fi radio.
* [/api/v1/wifi-radios](wifi-radios.md) - GET List Wi-Fi radio objects; POST Create a Wi-Fi radio.
* [/api/v1/wifi-roaming-groups/{id}/effective](wifi-roaming-groups-id-effective.md) - GET The Wi-Fi roaming group as one site or node sees it, with the origin of every overridden field.
* [/api/v1/wifi-roaming-groups/{id}/references](wifi-roaming-groups-id-references.md) - GET What this Wi-Fi roaming group uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/wifi-roaming-groups/{id}/used-by](wifi-roaming-groups-id-used-by.md) - GET List the objects that reference this Wi-Fi roaming group.
* [/api/v1/wifi-roaming-groups/{id}/uses](wifi-roaming-groups-id-uses.md) - GET List the objects this Wi-Fi roaming group references.
* [/api/v1/wifi-roaming-groups/{id}](wifi-roaming-groups-id.md) - DELETE Delete a Wi-Fi roaming group; GET Read a Wi-Fi roaming group; PUT Replace a Wi-Fi roaming group.
* [/api/v1/wifi-roaming-groups](wifi-roaming-groups.md) - GET List Wi-Fi roaming group objects; POST Create a Wi-Fi roaming group.
* [/api/v1/wireless-controllers/{id}/effective](wireless-controllers-id-effective.md) - GET The Wireless controller as one site or node sees it, with the origin of every overridden field.
* [/api/v1/wireless-controllers/{id}/references](wireless-controllers-id-references.md) - GET What this Wireless controller uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/wireless-controllers/{id}/used-by](wireless-controllers-id-used-by.md) - GET List the objects that reference this Wireless controller.
* [/api/v1/wireless-controllers/{id}/uses](wireless-controllers-id-uses.md) - GET List the objects this Wireless controller references.
* [/api/v1/wireless-controllers/{id}](wireless-controllers-id.md) - DELETE Delete a Wireless controller; GET Read a Wireless controller; PUT Replace a Wireless controller.
* [/api/v1/wireless-controllers](wireless-controllers.md) - GET List Wireless controller objects; POST Create a Wireless controller.
* [/api/v1/wlc](wlc.md) - GET The wireless controllers' newest reads: each access point with its radios (channel, width, power, utilisation, clients), the wireless networks it sends with their VLAN, and its uplink; read only.
* [/api/v1/xdp-filters/{id}/effective](xdp-filters-id-effective.md) - GET The Early drop as one site or node sees it, with the origin of every overridden field.
* [/api/v1/xdp-filters/{id}/references](xdp-filters-id-references.md) - GET What this Early drop uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/xdp-filters/{id}/used-by](xdp-filters-id-used-by.md) - GET List the objects that reference this Early drop.
* [/api/v1/xdp-filters/{id}/uses](xdp-filters-id-uses.md) - GET List the objects this Early drop references.
* [/api/v1/xdp-filters/{id}](xdp-filters-id.md) - DELETE Delete a Early drop; GET Read a Early drop; PUT Replace a Early drop.
* [/api/v1/xdp-filters](xdp-filters.md) - GET List Early drop objects; POST Create a Early drop.
* [/api/v1/zone-matrix](zone-matrix.md) - GET For every pair of zones, and from every zone to the firewall, how much new traffic passes (all, some, none) and which rules decide it; the policy lookup's answer for any connection between them.
* [/api/v1/zones/{id}/effective](zones-id-effective.md) - GET The Zone as one site or node sees it, with the origin of every overridden field.
* [/api/v1/zones/{id}/references](zones-id-references.md) - GET What this Zone uses or what uses it, up to three steps away: direct references with their role, objects made with it, and relations derived from addresses.
* [/api/v1/zones/{id}/used-by](zones-id-used-by.md) - GET List the objects that reference this Zone.
* [/api/v1/zones/{id}/uses](zones-id-uses.md) - GET List the objects this Zone references.
* [/api/v1/zones/{id}](zones-id.md) - DELETE Delete a Zone; GET Read a Zone; PUT Replace a Zone.
* [/api/v1/zones](zones.md) - GET List Zone objects; POST Create a Zone.

# Moved

* [/api/ip/](console-ip.md) - Removed: an address is looked up at GET /api/v1/extdata/lookup (ADR 0032, Q4); this stub stays for one release.
