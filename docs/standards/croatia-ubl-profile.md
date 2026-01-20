# Croatia eRačun format requirements (Fiskalizacija 2.0)

This document captures the confirmed invoice format requirements for Croatia's
eRačun system, including UBL and CII support, CustomizationID/ProfileID values,
and HR extensions.

## Supported invoice formats

Croatia's eRačun system supports **both** of the following EN 16931-compliant
XML formats (as specified by FINA technical specification):

1. **UBL 2.1** (Universal Business Language) - Invoice and CreditNote
2. **UN/CEFACT CII** (Cross Industry Invoice) - D16B standard

The `XMLStandard` field in the FINA web service envelope accepts either "UBL"
or "CII" as valid values. The choice of format does not affect the
SpecificationIdentifier or CIUS compliance requirements.

For implementation, UBL 2.1 is the primary format used and recommended by
Croatian authorities. CII support is required for interoperability with
European partners who may send invoices in CII format.

## CustomizationID

- Domestic B2B (CIUS 2025 + extensions):
  `urn:cen.eu:en16931:2017#compliant#urn:mfin.gov.hr:cius-2025:1.0#conformant#urn:mfin.gov.hr:ext-2025:1.0`
- EN16931-only (base EU norm): `urn:cen.eu:en16931:2017`
- Peppol BIS Billing 3.0 (Peppol network):
  `urn:cen.eu:en16931:2017#compliant#urn:fdc:peppol.eu:2017:poacc:billing:3.0`

Source: FINA technical specification for sending invoices via web services.
https://www.fina.hr/digitalizacija-poslovanja/e-racun/tehnicka-specifikacija/tehnicka-specifikacija-slanje-racuna-web-servisom

## ProfileID

CIUS requires process codes for `cbc:ProfileID` (P1-P12 or `P99:<customer-code>`).
Default for standard invoices is `P1`.

Source: Porezna CIUS 2025 specification with extensions.
https://porezna.gov.hr/fiskalizacija/api/dokumenti/164

## HR extension schema

The HR extension aggregate components use:
`urn:mfin.gov.hr:schema:xsd:HRExtensionAggregateComponents-1`
(see `HRExtensionAggregateComponents-1.xsd`), and are wired into
`UBL-CommonExtensionComponents-2.1.xsd` in the published bundle.

Source: UBL 2.1 + HR extension bundle.
https://porezna.gov.hr/fiskalizacija/api/dokumenti/96
