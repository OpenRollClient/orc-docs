# Rule: I Prefix for Contracts

## Summary

All contract-like definitions MUST use the `I` prefix, including interfaces, contract enums, flags, request params, and response params.

## Rationale

A single contract naming convention allows immediate recognition of schema-level types and separates contracts from mutable model/service classes.

## The Rule

1. Contract interfaces MUST use `I` prefix (`IUser`, `IBookEntry`).
2. Contract flag enums MUST use `E` prefix and `Flags` suffix (`EUserFlags`, `EUserRequestParamsFlags`).
3. Request/response parameter contracts MUST use `I...RequestParams` and `I...ResponseParams` naming.
4. Mutable classes MUST NOT use `I` prefix.
