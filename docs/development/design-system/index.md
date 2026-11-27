# Directories

* [assets](assets/) - 3 concepts
* [components](components/) - The specification of each UI component

# Design Rule

* [Component architecture](Component-architecture.md) - How components are built so they stay small as the console grows.
* [Interface rules](Interface-rules.md) - The implementation rules every screen of the console, the login page and the websites follows.
* [design-system](README.md) - Testudo is a firewall first. The console speaks the language of firewall and Windows administrators, shows the state of the network at a glance, and lets every object be found, referenced and changed in one consistent way. These rules…
* [Review gate](Review-gate.md) - A screen, component or page is done when every line below holds.
* [Taste: what reads as made, not generated](Taste.md) - Testudo is judged by security people who distrust anything that looks generated.
* [Laws of UX in Testudo](UX-laws.md) - Every screen of the console, the TUI and the websites is checked against these laws.
* [Vocabulary](Vocabulary.md) - The console names what an administrator manages.
* [Product and company websites](Websites.md) - testudo's product site and dateo.io follow the same tokens, logo rules and Taste rules as the console, with these additions for marketing pages.
* [Empty states](empty-states.md) - One component for every empty page or table: an icon, a title, one sentence and at most one action, by variant; the catalogue of every empty state the console shows.
* [Audit: firewall rules for users and groups (prompt 11, step 1)](identity-rules.md) - What the brief does not mention, and changes the work:
* [List fields (prompt 10, audit)](list-fields.md) - List fields (prompt 10, audit).
* [Audit: list inputs, granular rules, one rule base (prompt 10, step 1)](policy-matching.md) - on the server (dive,<rule>); internal/model/validate.go has a table of rules with a description and, where one exists, a JSON Schema pattern that the schema exports.
