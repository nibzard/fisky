# Croatia eFiskalizacija and eIzvjestavanje WS behavior (recipient fiscalization)

This note confirms how recipient fiscalization works in the Croatian fiscalization
web services and lists the message types the WS accepts.

## Recipient fiscalization (eFiskalizacija)

- Fiscalization for eRacun is initiated by either the issuer (outbound) or the
  recipient (inbound) using the same eFiskalizacija service and the
  `EvidentirajERacun` method. The WS accepts `EvidentirajERacunZahtjev` and returns
  `EvidentirajERacunOdgovor`.
- The request header includes `vrstaERacuna` to mark the direction:
  `I` = outbound (izlazni), `U` = inbound (ulazni). Recipient fiscalization uses `U`.
- Recipient-relevant validation includes:
  - OIB checks for issuer and recipient.
  - For inbound (`U`) records, the recipient OIB must be consistent across all
    `ERacun` entries in the message.
  - PT authorization for the taxpayer OIB in the message.
  - Uniqueness by identifier + `vrstaERacuna`:
    inbound and outbound may share an identifier, but duplicate inbound or
    outbound records are rejected.

## Message types (business messages)

The specification defines four business message types, split across two services:

- eFiskalizacija:
  - `EvidentirajERacun` (fiscalization of inbound/outbound eRacun)
- eIzvjestavanje:
  - `EvidentirajNaplatu` (payment)
  - `EvidentirajOdbijanje` (rejection)
  - `EvidentirajIsporukuZaKojuNijeIzdanERacun` (fallback when eRacun was not issued)

For recipient rejection, the recipient submits `EvidentirajOdbijanje`. The
specification states this is only accepted after the inbound eRacun has been
fiscalized.

## Transport and security behavior

- SOAP/HTTPS (SOAP 1.1, document-literal), synchronous responses.
- Messages must be signed with XAdES-BES. The `Signature` element is embedded in
  the request element and references the request `id` attribute.
- One-way TLS is required; the spec lists separate test and production endpoints.

## Endpoints (from the fiscalization spec)

- Test: `https://cistest.apis-it.hr:8509/FiskalizacijaServiceEprod`
- Production: `https://cis.porezna-uprava.hr:8509/FiskalizacijaService`

## Sources

- Technical specification: https://porezna.gov.hr/fiskalizacija/api/dokumenti/177
- eFiskalizacija schema (WSDL/XSD): https://porezna.gov.hr/fiskalizacija/api/dokumenti/175
- eIzvjestavanje schema (WSDL/XSD): https://porezna.gov.hr/fiskalizacija/api/dokumenti/176
