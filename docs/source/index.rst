.. note:: Please make sure you are looking at the documentation that
	  matches the version of the software you are using. See the
	  version label at the top of the navigation panel on the left.
	  You can change it using selector at the bottom of that
	  navigation panel.

MapleAI Fabric — Programmable State Intelligence
================================================

.. note::
   This documentation set is published for **MapleAI Fabric**, a MapleAI
   distribution of Hyperledger Fabric. Protocol behaviour remains Fabric-
   compatible. Licence and attribution: see ``ATTRIBUTION.md`` in the
   repository root. Upstream project: https://github.com/hyperledger/fabric

.. image:: images/mapleai_fabric_mark.svg
   :alt: MapleAI Fabric

.. image:: images/hyperledger_fabric_logo_color.png
   :alt: Based on Hyperledger Fabric

Enterprise-grade permissioned state fabric — modular, private, and built
for multi-party programmable intelligence on a verifiable ledger substrate.

The platform core is protocol-compatible with Hyperledger Fabric. On top of it,
MapleAI adds a deterministic **intent layer** (``pkg/stateintel``) and the
``maple`` operator CLI, which evaluate proposed state transitions against
explicit authority, preconditions and risk policy before they become endorsed
transactions. Read :doc:`mapleai_fabric_identity` for what changed and
:doc:`state-intelligence` for the capability itself.

.. toctree::
   :maxdepth: 1

   mapleai_fabric_identity
   state-intelligence
   whatis
   whatsnew
   key_concepts
   getting_started
   getting_started_run_fabric
   tutorials
   deployment_guide_overview
   ops_guide
   upgrade
   command_ref
   architecture
   Fabric-FAQ
   CONTRIBUTING
   glossary
   releases
   questions
   status

.. note:: If you have questions not addressed by this documentation, or run into
          issues with any of the tutorials, please visit the :doc:`questions`
          page for some tips on where to find additional help.

.. Licensed under Creative Commons Attribution 4.0 International License
   https://creativecommons.org/licenses/by/4.0/
