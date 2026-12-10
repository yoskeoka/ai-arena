import type {
  AiBot,
  AiBotListResponse,
  AiSubmission,
  AiSubmissionListResponse,
  AiSubmissionRequest,
  AiSubmissionRevision,
  ArtifactAccessMetadata,
  AuthPrincipal,
  BotRevisionRequest,
  BotRevisionResponse,
  EligibleBot,
  EligibleBotListResponse,
  File,
  GameBundleAdmission,
  GameMetadata,
  GameRegistration,
  GameRegistrationListResponse,
  GameRegistrationRequest,
  HealthResponse,
  MatchDetailResponse,
  MatchRequest,
  MatchRequestCreateRequest,
  MatchRequestListResponse,
  MatchRequestParticipant,
  PathRefs,
  Placement,
  PublicMatch,
  PublicMatchDetail,
  PublicMatchListResponse,
  PublicMatchPagination,
  PublicParticipant,
  PublicReplayMetadata,
  PublicReplayResponse,
  PublicStateResponse,
  RankingEntry,
  RankingScope,
  RankingSnapshot,
  ReplayInputs,
  ResultListItem,
  ResultSummary,
  RunListResponse,
  SessionStatusResponse,
  SignupInviteRequest,
  SignupInviteResponse,
  StoredRankingSnapshot,
  SubmittedPlayer,
  VerificationSummary,
  VersionResponse,
} from "../models.js";

export function decodeBase64(value: string): Uint8Array | undefined {
  if (!value) {
    return value as any;
  }
  // Normalize Base64URL to Base64
  const base64 = value
    .replace(/-/g, "+")
    .replace(/_/g, "/")
    .padEnd(value.length + ((4 - (value.length % 4)) % 4), "=");

  return new Uint8Array(Buffer.from(base64, "base64"));
}
export function encodeUint8Array(
  value: Uint8Array | undefined | null,
  encoding: BufferEncoding,
): string | undefined {
  if (!value) {
    return value as any;
  }
  return Buffer.from(value).toString(encoding);
}
export function dateDeserializer(date?: string | null): Date {
  if (!date) {
    return date as any;
  }

  return new Date(date);
}
export function dateRfc7231Deserializer(date?: string | null): Date {
  if (!date) {
    return date as any;
  }

  return new Date(date);
}
export function dateRfc3339Serializer(date?: Date | null): string {
  if (!date) {
    return date as any;
  }

  return date.toISOString();
}
export function dateRfc7231Serializer(date?: Date | null): string {
  if (!date) {
    return date as any;
  }

  return date.toUTCString();
}
export function dateUnixTimestampSerializer(date?: Date | null): number {
  if (!date) {
    return date as any;
  }

  return Math.floor(date.getTime() / 1000);
}
export function dateUnixTimestampDeserializer(date?: number | null): Date {
  if (!date) {
    return date as any;
  }

  return new Date(date * 1000);
}
export function createGameRegistrationPayloadToTransport(
  payload: GameRegistrationRequest,
) {
  return jsonGameRegistrationRequestToTransportTransform(payload)!;
}
export function createAiSubmissionPayloadToTransport(
  payload: AiSubmissionRequest,
) {
  return jsonAiSubmissionRequestToTransportTransform(payload)!;
}
export function createOrReviseBotPayloadToTransport(
  payload: BotRevisionRequest,
) {
  return jsonBotRevisionRequestToTransportTransform(payload)!;
}
export function createMatchRequestPayloadToTransport(
  payload: MatchRequestCreateRequest,
) {
  return jsonMatchRequestCreateRequestToTransportTransform(payload)!;
}
export function createSignupInvitePayloadToTransport(
  payload: SignupInviteRequest,
) {
  return jsonSignupInviteRequestToTransportTransform(payload)!;
}
export function jsonHealthResponseToTransportTransform(
  input_?: HealthResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    api: input_.api,
    worker: input_.worker,
  }!;
}
export function jsonHealthResponseToApplicationTransform(
  input_?: any,
): HealthResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    api: input_.api,
    worker: input_.worker,
  }!;
}
export function jsonVersionResponseToTransportTransform(
  input_?: VersionResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    version_sha: input_.versionSha,
  }!;
}
export function jsonVersionResponseToApplicationTransform(
  input_?: any,
): VersionResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    versionSha: input_.version_sha,
  }!;
}
export function jsonSessionStatusResponseToTransportTransform(
  input_?: SessionStatusResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    auth_mode: input_.authMode,
    authenticated: input_.authenticated,
    principal: jsonAuthPrincipalToTransportTransform(input_.principal),
    local_oidc_available: input_.localOidcAvailable,
  }!;
}
export function jsonSessionStatusResponseToApplicationTransform(
  input_?: any,
): SessionStatusResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    authMode: input_.auth_mode,
    authenticated: input_.authenticated,
    principal: jsonAuthPrincipalToApplicationTransform(input_.principal),
    localOidcAvailable: input_.local_oidc_available,
  }!;
}
export function jsonAuthPrincipalToTransportTransform(
  input_?: AuthPrincipal | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    account_id: input_.accountId,
    provider: input_.provider,
    provider_login: input_.providerLogin,
    provider_email: input_.providerEmail,
    roles: jsonArrayStringToTransportTransform(input_.roles),
  }!;
}
export function jsonAuthPrincipalToApplicationTransform(
  input_?: any,
): AuthPrincipal {
  if (!input_) {
    return input_ as any;
  }
  return {
    accountId: input_.account_id,
    provider: input_.provider,
    providerLogin: input_.provider_login,
    providerEmail: input_.provider_email,
    roles: jsonArrayStringToApplicationTransform(input_.roles),
  }!;
}
export function jsonArrayStringToTransportTransform(
  items_?: Array<string> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = item as any;
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayStringToApplicationTransform(
  items_?: any,
): Array<string> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = item as any;
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonGameRegistrationListResponseToTransportTransform(
  input_?: GameRegistrationListResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayGameRegistrationToTransportTransform(input_.items),
  }!;
}
export function jsonGameRegistrationListResponseToApplicationTransform(
  input_?: any,
): GameRegistrationListResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayGameRegistrationToApplicationTransform(input_.items),
  }!;
}
export function jsonArrayGameRegistrationToTransportTransform(
  items_?: Array<GameRegistration> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonGameRegistrationToTransportTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayGameRegistrationToApplicationTransform(
  items_?: any,
): Array<GameRegistration> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonGameRegistrationToApplicationTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonGameRegistrationToTransportTransform(
  input_?: GameRegistration | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    registration_id: input_.registrationId,
    game: jsonGameMetadataToTransportTransform(input_.game),
    artifact_id: input_.artifactId,
    player_count: input_.playerCount,
    max_active_bots_per_owner: input_.maxActiveBotsPerOwner,
    build_mode: input_.buildMode,
    builder_id: input_.builderId,
    supported_rulesets: jsonArrayStringToTransportTransform(
      input_.supportedRulesets,
    ),
    source: input_.source,
    source_id: input_.sourceId,
  }!;
}
export function jsonGameRegistrationToApplicationTransform(
  input_?: any,
): GameRegistration {
  if (!input_) {
    return input_ as any;
  }
  return {
    registrationId: input_.registration_id,
    game: jsonGameMetadataToApplicationTransform(input_.game),
    artifactId: input_.artifact_id,
    playerCount: input_.player_count,
    maxActiveBotsPerOwner: input_.max_active_bots_per_owner,
    buildMode: input_.build_mode,
    builderId: input_.builder_id,
    supportedRulesets: jsonArrayStringToApplicationTransform(
      input_.supported_rulesets,
    ),
    source: input_.source,
    sourceId: input_.source_id,
  }!;
}
export function jsonGameMetadataToTransportTransform(
  input_?: GameMetadata | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    game_id: input_.gameId,
    game_version: input_.gameVersion,
    ruleset_version: input_.rulesetVersion,
  }!;
}
export function jsonGameMetadataToApplicationTransform(
  input_?: any,
): GameMetadata {
  if (!input_) {
    return input_ as any;
  }
  return {
    gameId: input_.game_id,
    gameVersion: input_.game_version,
    rulesetVersion: input_.ruleset_version,
  }!;
}
export function jsonGameRegistrationRequestToTransportTransform(
  input_?: GameRegistrationRequest | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    registration_id: input_.registrationId,
    game: jsonGameMetadataToTransportTransform(input_.game),
    artifact_id: input_.artifactId,
    ruleset_version: input_.rulesetVersion,
  }!;
}
export function jsonGameRegistrationRequestToApplicationTransform(
  input_?: any,
): GameRegistrationRequest {
  if (!input_) {
    return input_ as any;
  }
  return {
    registrationId: input_.registration_id,
    game: jsonGameMetadataToApplicationTransform(input_.game),
    artifactId: input_.artifact_id,
    rulesetVersion: input_.ruleset_version,
  }!;
}
export function jsonFileToTransportTransform(input_?: File | null): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    contentType: input_.contentType,
    filename: input_.filename,
    contents: input_.contents,
  }!;
}
export function jsonFileToApplicationTransform(input_?: any): File {
  if (!input_) {
    return input_ as any;
  }
  return {
    contentType: input_.contentType,
    filename: input_.filename,
    contents: input_.contents,
  }!;
}
export function jsonGameBundleAdmissionToTransportTransform(
  input_?: GameBundleAdmission | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    game_id: input_.gameId,
    game_version: input_.gameVersion,
    artifact_id: input_.artifactId,
    build_mode: input_.buildMode,
    builder_id: input_.builderId,
    supported_rulesets: jsonArrayStringToTransportTransform(
      input_.supportedRulesets,
    ),
  }!;
}
export function jsonGameBundleAdmissionToApplicationTransform(
  input_?: any,
): GameBundleAdmission {
  if (!input_) {
    return input_ as any;
  }
  return {
    gameId: input_.game_id,
    gameVersion: input_.game_version,
    artifactId: input_.artifact_id,
    buildMode: input_.build_mode,
    builderId: input_.builder_id,
    supportedRulesets: jsonArrayStringToApplicationTransform(
      input_.supported_rulesets,
    ),
  }!;
}
export function jsonAiSubmissionListResponseToTransportTransform(
  input_?: AiSubmissionListResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayAiSubmissionToTransportTransform(input_.items),
  }!;
}
export function jsonAiSubmissionListResponseToApplicationTransform(
  input_?: any,
): AiSubmissionListResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayAiSubmissionToApplicationTransform(input_.items),
  }!;
}
export function jsonArrayAiSubmissionToTransportTransform(
  items_?: Array<AiSubmission> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonAiSubmissionToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayAiSubmissionToApplicationTransform(
  items_?: any,
): Array<AiSubmission> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonAiSubmissionToApplicationTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonAiSubmissionToTransportTransform(
  input_?: AiSubmission | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    ai_submission_id: input_.aiSubmissionId,
    game_registration_id: input_.gameRegistrationId,
    game: jsonGameMetadataToTransportTransform(input_.game),
    artifact_ref: input_.artifactRef,
    artifact_id: input_.artifactId,
    display_name: input_.displayName,
    runtime_kind: input_.runtimeKind,
    ai_id: input_.aiId,
    validation_state: input_.validationState,
    source: input_.source,
    source_id: input_.sourceId,
  }!;
}
export function jsonAiSubmissionToApplicationTransform(
  input_?: any,
): AiSubmission {
  if (!input_) {
    return input_ as any;
  }
  return {
    aiSubmissionId: input_.ai_submission_id,
    gameRegistrationId: input_.game_registration_id,
    game: jsonGameMetadataToApplicationTransform(input_.game),
    artifactRef: input_.artifact_ref,
    artifactId: input_.artifact_id,
    displayName: input_.display_name,
    runtimeKind: input_.runtime_kind,
    aiId: input_.ai_id,
    validationState: input_.validation_state,
    source: input_.source,
    sourceId: input_.source_id,
  }!;
}
export function jsonAiSubmissionRequestToTransportTransform(
  input_?: AiSubmissionRequest | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    ai_submission_id: input_.aiSubmissionId,
    game_registration_id: input_.gameRegistrationId,
    artifact_ref: input_.artifactRef,
    display_name: input_.displayName,
  }!;
}
export function jsonAiSubmissionRequestToApplicationTransform(
  input_?: any,
): AiSubmissionRequest {
  if (!input_) {
    return input_ as any;
  }
  return {
    aiSubmissionId: input_.ai_submission_id,
    gameRegistrationId: input_.game_registration_id,
    artifactRef: input_.artifact_ref,
    displayName: input_.display_name,
  }!;
}
export function jsonBotRevisionRequestToTransportTransform(
  input_?: BotRevisionRequest | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    scope_id: input_.scopeId,
    bot_id: input_.botId,
    bot_name: input_.botName,
    artifact_id: input_.artifactId,
  }!;
}
export function jsonBotRevisionRequestToApplicationTransform(
  input_?: any,
): BotRevisionRequest {
  if (!input_) {
    return input_ as any;
  }
  return {
    scopeId: input_.scope_id,
    botId: input_.bot_id,
    botName: input_.bot_name,
    artifactId: input_.artifact_id,
  }!;
}
export function jsonBotRevisionResponseToTransportTransform(
  input_?: BotRevisionResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    bot: jsonAiBotToTransportTransform(input_.bot),
    revision: jsonAiSubmissionRevisionToTransportTransform(input_.revision),
  }!;
}
export function jsonBotRevisionResponseToApplicationTransform(
  input_?: any,
): BotRevisionResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    bot: jsonAiBotToApplicationTransform(input_.bot),
    revision: jsonAiSubmissionRevisionToApplicationTransform(input_.revision),
  }!;
}
export function jsonAiBotToTransportTransform(input_?: AiBot | null): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    bot_id: input_.botId,
    scope_id: input_.scopeId,
    bot_name: input_.botName,
    lifecycle_state: input_.lifecycleState,
    active_submission_id: input_.activeSubmissionId,
  }!;
}
export function jsonAiBotToApplicationTransform(input_?: any): AiBot {
  if (!input_) {
    return input_ as any;
  }
  return {
    botId: input_.bot_id,
    scopeId: input_.scope_id,
    botName: input_.bot_name,
    lifecycleState: input_.lifecycle_state,
    activeSubmissionId: input_.active_submission_id,
  }!;
}
export function jsonAiSubmissionRevisionToTransportTransform(
  input_?: AiSubmissionRevision | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    ai_submission_id: input_.aiSubmissionId,
    bot_id: input_.botId,
    artifact_id: input_.artifactId,
    validation_state: input_.validationState,
    created_at: input_.createdAt,
  }!;
}
export function jsonAiSubmissionRevisionToApplicationTransform(
  input_?: any,
): AiSubmissionRevision {
  if (!input_) {
    return input_ as any;
  }
  return {
    aiSubmissionId: input_.ai_submission_id,
    botId: input_.bot_id,
    artifactId: input_.artifact_id,
    validationState: input_.validation_state,
    createdAt: input_.created_at,
  }!;
}
export function jsonAiBotListResponseToTransportTransform(
  input_?: AiBotListResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayAiBotToTransportTransform(input_.items),
  }!;
}
export function jsonAiBotListResponseToApplicationTransform(
  input_?: any,
): AiBotListResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayAiBotToApplicationTransform(input_.items),
  }!;
}
export function jsonArrayAiBotToTransportTransform(
  items_?: Array<AiBot> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonAiBotToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayAiBotToApplicationTransform(
  items_?: any,
): Array<AiBot> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonAiBotToApplicationTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonEligibleBotListResponseToTransportTransform(
  input_?: EligibleBotListResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayEligibleBotToTransportTransform(input_.items),
  }!;
}
export function jsonEligibleBotListResponseToApplicationTransform(
  input_?: any,
): EligibleBotListResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayEligibleBotToApplicationTransform(input_.items),
  }!;
}
export function jsonArrayEligibleBotToTransportTransform(
  items_?: Array<EligibleBot> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonEligibleBotToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayEligibleBotToApplicationTransform(
  items_?: any,
): Array<EligibleBot> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonEligibleBotToApplicationTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonEligibleBotToTransportTransform(
  input_?: EligibleBot | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    bot_id: input_.botId,
    scope_id: input_.scopeId,
    bot_name: input_.botName,
    active_submission_id: input_.activeSubmissionId,
  }!;
}
export function jsonEligibleBotToApplicationTransform(
  input_?: any,
): EligibleBot {
  if (!input_) {
    return input_ as any;
  }
  return {
    botId: input_.bot_id,
    scopeId: input_.scope_id,
    botName: input_.bot_name,
    activeSubmissionId: input_.active_submission_id,
  }!;
}
export function jsonMatchRequestListResponseToTransportTransform(
  input_?: MatchRequestListResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayMatchRequestToTransportTransform(input_.items),
  }!;
}
export function jsonMatchRequestListResponseToApplicationTransform(
  input_?: any,
): MatchRequestListResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayMatchRequestToApplicationTransform(input_.items),
  }!;
}
export function jsonArrayMatchRequestToTransportTransform(
  items_?: Array<MatchRequest> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonMatchRequestToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayMatchRequestToApplicationTransform(
  items_?: any,
): Array<MatchRequest> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonMatchRequestToApplicationTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonMatchRequestToTransportTransform(
  input_?: MatchRequest | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    request_id: input_.requestId,
    game_registration_id: input_.gameRegistrationId,
    game: jsonGameMetadataToTransportTransform(input_.game),
    participants: jsonArrayMatchRequestParticipantToTransportTransform(
      input_.participants,
    ),
    output_dir: input_.outputDir,
    source: input_.source,
    source_id: input_.sourceId,
    match_id: input_.matchId,
    latest_run_id: input_.latestRunId,
    official_run_id: input_.officialRunId,
    lifecycle_state: input_.lifecycleState,
  }!;
}
export function jsonMatchRequestToApplicationTransform(
  input_?: any,
): MatchRequest {
  if (!input_) {
    return input_ as any;
  }
  return {
    requestId: input_.request_id,
    gameRegistrationId: input_.game_registration_id,
    game: jsonGameMetadataToApplicationTransform(input_.game),
    participants: jsonArrayMatchRequestParticipantToApplicationTransform(
      input_.participants,
    ),
    outputDir: input_.output_dir,
    source: input_.source,
    sourceId: input_.source_id,
    matchId: input_.match_id,
    latestRunId: input_.latest_run_id,
    officialRunId: input_.official_run_id,
    lifecycleState: input_.lifecycle_state,
  }!;
}
export function jsonArrayMatchRequestParticipantToTransportTransform(
  items_?: Array<MatchRequestParticipant> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonMatchRequestParticipantToTransportTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayMatchRequestParticipantToApplicationTransform(
  items_?: any,
): Array<MatchRequestParticipant> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonMatchRequestParticipantToApplicationTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonMatchRequestParticipantToTransportTransform(
  input_?: MatchRequestParticipant | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    player_id: input_.playerId,
    bot_id: input_.botId,
    ai_submission_id: input_.aiSubmissionId,
  }!;
}
export function jsonMatchRequestParticipantToApplicationTransform(
  input_?: any,
): MatchRequestParticipant {
  if (!input_) {
    return input_ as any;
  }
  return {
    playerId: input_.player_id,
    botId: input_.bot_id,
    aiSubmissionId: input_.ai_submission_id,
  }!;
}
export function jsonMatchRequestCreateRequestToTransportTransform(
  input_?: MatchRequestCreateRequest | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    scope_id: input_.scopeId,
    bot_ids: jsonArrayStringToTransportTransform(input_.botIds),
  }!;
}
export function jsonMatchRequestCreateRequestToApplicationTransform(
  input_?: any,
): MatchRequestCreateRequest {
  if (!input_) {
    return input_ as any;
  }
  return {
    scopeId: input_.scope_id,
    botIds: jsonArrayStringToApplicationTransform(input_.bot_ids),
  }!;
}
export function jsonSignupInviteRequestToTransportTransform(
  input_?: SignupInviteRequest | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    role: input_.role,
    ttl: input_.ttl,
  }!;
}
export function jsonSignupInviteRequestToApplicationTransform(
  input_?: any,
): SignupInviteRequest {
  if (!input_) {
    return input_ as any;
  }
  return {
    role: input_.role,
    ttl: input_.ttl,
  }!;
}
export function jsonSignupInviteResponseToTransportTransform(
  input_?: SignupInviteResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    invite_token: input_.inviteToken,
    role: input_.role,
    expires_at: input_.expiresAt,
    invite_url: input_.inviteUrl,
  }!;
}
export function jsonSignupInviteResponseToApplicationTransform(
  input_?: any,
): SignupInviteResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    inviteToken: input_.invite_token,
    role: input_.role,
    expiresAt: input_.expires_at,
    inviteUrl: input_.invite_url,
  }!;
}
export function jsonStoredRankingSnapshotToTransportTransform(
  input_?: StoredRankingSnapshot | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    locator: input_.locator,
    snapshot: jsonRankingSnapshotToTransportTransform(input_.snapshot),
  }!;
}
export function jsonStoredRankingSnapshotToApplicationTransform(
  input_?: any,
): StoredRankingSnapshot {
  if (!input_) {
    return input_ as any;
  }
  return {
    locator: input_.locator,
    snapshot: jsonRankingSnapshotToApplicationTransform(input_.snapshot),
  }!;
}
export function jsonRankingSnapshotToTransportTransform(
  input_?: RankingSnapshot | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    version: input_.version,
    scope: jsonRankingScopeToTransportTransform(input_.scope),
    applied_run_ids: jsonArrayStringToTransportTransform(input_.appliedRunIds),
    applied_match_ids: jsonArrayStringToTransportTransform(
      input_.appliedMatchIds,
    ),
    last_applied_run_id: input_.lastAppliedRunId,
    last_applied_match_id: input_.lastAppliedMatchId,
    completed_matches: input_.completedMatches,
    entries: jsonArrayRankingEntryToTransportTransform(input_.entries),
  }!;
}
export function jsonRankingSnapshotToApplicationTransform(
  input_?: any,
): RankingSnapshot {
  if (!input_) {
    return input_ as any;
  }
  return {
    version: input_.version,
    scope: jsonRankingScopeToApplicationTransform(input_.scope),
    appliedRunIds: jsonArrayStringToApplicationTransform(
      input_.applied_run_ids,
    ),
    appliedMatchIds: jsonArrayStringToApplicationTransform(
      input_.applied_match_ids,
    ),
    lastAppliedRunId: input_.last_applied_run_id,
    lastAppliedMatchId: input_.last_applied_match_id,
    completedMatches: input_.completed_matches,
    entries: jsonArrayRankingEntryToApplicationTransform(input_.entries),
  }!;
}
export function jsonRankingScopeToTransportTransform(
  input_?: RankingScope | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    game_id: input_.gameId,
    game_version: input_.gameVersion,
    ruleset_version: input_.rulesetVersion,
  }!;
}
export function jsonRankingScopeToApplicationTransform(
  input_?: any,
): RankingScope {
  if (!input_) {
    return input_ as any;
  }
  return {
    gameId: input_.game_id,
    gameVersion: input_.game_version,
    rulesetVersion: input_.ruleset_version,
  }!;
}
export function jsonArrayRankingEntryToTransportTransform(
  items_?: Array<RankingEntry> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonRankingEntryToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayRankingEntryToApplicationTransform(
  items_?: any,
): Array<RankingEntry> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonRankingEntryToApplicationTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonRankingEntryToTransportTransform(
  input_?: RankingEntry | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    bot_id: input_.botId,
    bot_name: input_.botName,
    last_player_id: input_.lastPlayerId,
    matches_played: input_.matchesPlayed,
    first_places: input_.firstPlaces,
    placement_counts: jsonRecordInt32ToTransportTransform(
      input_.placementCounts,
    ),
    last_run_id: input_.lastRunId,
    last_match_id: input_.lastMatchId,
    last_status: input_.lastStatus,
  }!;
}
export function jsonRankingEntryToApplicationTransform(
  input_?: any,
): RankingEntry {
  if (!input_) {
    return input_ as any;
  }
  return {
    botId: input_.bot_id,
    botName: input_.bot_name,
    lastPlayerId: input_.last_player_id,
    matchesPlayed: input_.matches_played,
    firstPlaces: input_.first_places,
    placementCounts: jsonRecordInt32ToApplicationTransform(
      input_.placement_counts,
    ),
    lastRunId: input_.last_run_id,
    lastMatchId: input_.last_match_id,
    lastStatus: input_.last_status,
  }!;
}
export function jsonRecordInt32ToTransportTransform(
  items_?: Record<string, any> | null,
): any {
  if (!items_) {
    return items_ as any;
  }

  const _transformedRecord: any = {};

  for (const [key, value] of Object.entries(items_ ?? {})) {
    const transformedItem = value as any;
    _transformedRecord[key] = transformedItem;
  }

  return _transformedRecord;
}
export function jsonRecordInt32ToApplicationTransform(
  items_?: any,
): Record<string, any> {
  if (!items_) {
    return items_ as any;
  }

  const _transformedRecord: any = {};

  for (const [key, value] of Object.entries(items_ ?? {})) {
    const transformedItem = value as any;
    _transformedRecord[key] = transformedItem;
  }

  return _transformedRecord;
}
export function jsonResultListItemToTransportTransform(
  input_?: ResultListItem | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    run_id: input_.runId,
    match_id: input_.matchId,
    attempt_count: input_.attemptCount,
    official: input_.official,
    game_id: input_.gameId,
    game_version: input_.gameVersion,
    ruleset_version: input_.rulesetVersion,
    lifecycle_state: input_.lifecycleState,
    worker_id: input_.workerId,
    terminal_status: input_.terminalStatus,
    error: input_.error,
    turn: input_.turn,
    placements: jsonArrayPlacementToTransportTransform(input_.placements),
    result_summary_path: input_.resultSummaryPath,
  }!;
}
export function jsonResultListItemToApplicationTransform(
  input_?: any,
): ResultListItem {
  if (!input_) {
    return input_ as any;
  }
  return {
    runId: input_.run_id,
    matchId: input_.match_id,
    attemptCount: input_.attempt_count,
    official: input_.official,
    gameId: input_.game_id,
    gameVersion: input_.game_version,
    rulesetVersion: input_.ruleset_version,
    lifecycleState: input_.lifecycle_state,
    workerId: input_.worker_id,
    terminalStatus: input_.terminal_status,
    error: input_.error,
    turn: input_.turn,
    placements: jsonArrayPlacementToApplicationTransform(input_.placements),
    resultSummaryPath: input_.result_summary_path,
  }!;
}
export function jsonArrayPlacementToTransportTransform(
  items_?: Array<Placement> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonPlacementToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayPlacementToApplicationTransform(
  items_?: any,
): Array<Placement> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonPlacementToApplicationTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonPlacementToTransportTransform(
  input_?: Placement | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    player_id: input_.playerId,
    place: input_.place,
  }!;
}
export function jsonPlacementToApplicationTransform(input_?: any): Placement {
  if (!input_) {
    return input_ as any;
  }
  return {
    playerId: input_.player_id,
    place: input_.place,
  }!;
}
export function jsonMatchDetailResponseToTransportTransform(
  input_?: MatchDetailResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    players: jsonArraySubmittedPlayerToTransportTransform(input_.players),
    output_dir: input_.outputDir,
    match_dir: input_.matchDir,
    record_path: input_.recordPath,
    player_stderr_paths: jsonRecordStringToTransportTransform(
      input_.playerStderrPaths,
    ),
    result_summary: jsonResultSummaryToTransportTransform(input_.resultSummary),
    replay_inputs: jsonReplayInputsToTransportTransform(input_.replayInputs),
    artifact_access: jsonRecordArtifactAccessMetadataToTransportTransform(
      input_.artifactAccess,
    ),
    run_id: input_.runId,
    match_id: input_.matchId,
    attempt_count: input_.attemptCount,
    official: input_.official,
    game_id: input_.gameId,
    game_version: input_.gameVersion,
    ruleset_version: input_.rulesetVersion,
    lifecycle_state: input_.lifecycleState,
    worker_id: input_.workerId,
    terminal_status: input_.terminalStatus,
    error: input_.error,
    turn: input_.turn,
    placements: jsonArrayPlacementToTransportTransform(input_.placements),
    result_summary_path: input_.resultSummaryPath,
  }!;
}
export function jsonMatchDetailResponseToApplicationTransform(
  input_?: any,
): MatchDetailResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    players: jsonArraySubmittedPlayerToApplicationTransform(input_.players),
    outputDir: input_.output_dir,
    matchDir: input_.match_dir,
    recordPath: input_.record_path,
    playerStderrPaths: jsonRecordStringToApplicationTransform(
      input_.player_stderr_paths,
    ),
    resultSummary: jsonResultSummaryToApplicationTransform(
      input_.result_summary,
    ),
    replayInputs: jsonReplayInputsToApplicationTransform(input_.replay_inputs),
    artifactAccess: jsonRecordArtifactAccessMetadataToApplicationTransform(
      input_.artifact_access,
    ),
    runId: input_.run_id,
    matchId: input_.match_id,
    attemptCount: input_.attempt_count,
    official: input_.official,
    gameId: input_.game_id,
    gameVersion: input_.game_version,
    rulesetVersion: input_.ruleset_version,
    lifecycleState: input_.lifecycle_state,
    workerId: input_.worker_id,
    terminalStatus: input_.terminal_status,
    error: input_.error,
    turn: input_.turn,
    placements: jsonArrayPlacementToApplicationTransform(input_.placements),
    resultSummaryPath: input_.result_summary_path,
  }!;
}
export function jsonArraySubmittedPlayerToTransportTransform(
  items_?: Array<SubmittedPlayer> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonSubmittedPlayerToTransportTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArraySubmittedPlayerToApplicationTransform(
  items_?: any,
): Array<SubmittedPlayer> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonSubmittedPlayerToApplicationTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonSubmittedPlayerToTransportTransform(
  input_?: SubmittedPlayer | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    player_id: input_.playerId,
    bot_id: input_.botId,
    bot_name: input_.botName,
    ai_submission_id: input_.aiSubmissionId,
    artifact_ref: input_.artifactRef,
    artifact_id: input_.artifactId,
  }!;
}
export function jsonSubmittedPlayerToApplicationTransform(
  input_?: any,
): SubmittedPlayer {
  if (!input_) {
    return input_ as any;
  }
  return {
    playerId: input_.player_id,
    botId: input_.bot_id,
    botName: input_.bot_name,
    aiSubmissionId: input_.ai_submission_id,
    artifactRef: input_.artifact_ref,
    artifactId: input_.artifact_id,
  }!;
}
export function jsonRecordStringToTransportTransform(
  items_?: Record<string, any> | null,
): any {
  if (!items_) {
    return items_ as any;
  }

  const _transformedRecord: any = {};

  for (const [key, value] of Object.entries(items_ ?? {})) {
    const transformedItem = value as any;
    _transformedRecord[key] = transformedItem;
  }

  return _transformedRecord;
}
export function jsonRecordStringToApplicationTransform(
  items_?: any,
): Record<string, any> {
  if (!items_) {
    return items_ as any;
  }

  const _transformedRecord: any = {};

  for (const [key, value] of Object.entries(items_ ?? {})) {
    const transformedItem = value as any;
    _transformedRecord[key] = transformedItem;
  }

  return _transformedRecord;
}
export function jsonResultSummaryToTransportTransform(
  input_?: ResultSummary | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    match_id: input_.matchId,
    game_id: input_.gameId,
    game_version: input_.gameVersion,
    ruleset_version: input_.rulesetVersion,
    status: input_.status,
    turn: input_.turn,
    placements: jsonArrayPlacementToTransportTransform(input_.placements),
    artifact_paths: jsonPathRefsToTransportTransform(input_.artifactPaths),
    error: input_.error,
  }!;
}
export function jsonResultSummaryToApplicationTransform(
  input_?: any,
): ResultSummary {
  if (!input_) {
    return input_ as any;
  }
  return {
    matchId: input_.match_id,
    gameId: input_.game_id,
    gameVersion: input_.game_version,
    rulesetVersion: input_.ruleset_version,
    status: input_.status,
    turn: input_.turn,
    placements: jsonArrayPlacementToApplicationTransform(input_.placements),
    artifactPaths: jsonPathRefsToApplicationTransform(input_.artifact_paths),
    error: input_.error,
  }!;
}
export function jsonPathRefsToTransportTransform(
  input_?: PathRefs | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    record: input_.record,
    structured_log: input_.structuredLog,
    snapshot: input_.snapshot,
    exported_snapshot: input_.exportedSnapshot,
    history: input_.history,
  }!;
}
export function jsonPathRefsToApplicationTransform(input_?: any): PathRefs {
  if (!input_) {
    return input_ as any;
  }
  return {
    record: input_.record,
    structuredLog: input_.structured_log,
    snapshot: input_.snapshot,
    exportedSnapshot: input_.exported_snapshot,
    history: input_.history,
  }!;
}
export function jsonReplayInputsToTransportTransform(
  input_?: ReplayInputs | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    record_path: input_.recordPath,
    snapshot_path: input_.snapshotPath,
    history_path: input_.historyPath,
    exported_snapshot_path: input_.exportedSnapshotPath,
    verification: jsonVerificationSummaryToTransportTransform(
      input_.verification,
    ),
  }!;
}
export function jsonReplayInputsToApplicationTransform(
  input_?: any,
): ReplayInputs {
  if (!input_) {
    return input_ as any;
  }
  return {
    recordPath: input_.record_path,
    snapshotPath: input_.snapshot_path,
    historyPath: input_.history_path,
    exportedSnapshotPath: input_.exported_snapshot_path,
    verification: jsonVerificationSummaryToApplicationTransform(
      input_.verification,
    ),
  }!;
}
export function jsonVerificationSummaryToTransportTransform(
  input_?: VerificationSummary | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    issues: jsonArrayStringToTransportTransform(input_.issues),
  }!;
}
export function jsonVerificationSummaryToApplicationTransform(
  input_?: any,
): VerificationSummary {
  if (!input_) {
    return input_ as any;
  }
  return {
    issues: jsonArrayStringToApplicationTransform(input_.issues),
  }!;
}
export function jsonRecordArtifactAccessMetadataToTransportTransform(
  items_?: Record<string, any> | null,
): any {
  if (!items_) {
    return items_ as any;
  }

  const _transformedRecord: any = {};

  for (const [key, value] of Object.entries(items_ ?? {})) {
    const transformedItem = jsonArtifactAccessMetadataToTransportTransform(
      value as any,
    );
    _transformedRecord[key] = transformedItem;
  }

  return _transformedRecord;
}
export function jsonRecordArtifactAccessMetadataToApplicationTransform(
  items_?: any,
): Record<string, any> {
  if (!items_) {
    return items_ as any;
  }

  const _transformedRecord: any = {};

  for (const [key, value] of Object.entries(items_ ?? {})) {
    const transformedItem = jsonArtifactAccessMetadataToApplicationTransform(
      value as any,
    );
    _transformedRecord[key] = transformedItem;
  }

  return _transformedRecord;
}
export function jsonArtifactAccessMetadataToTransportTransform(
  input_?: ArtifactAccessMetadata | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    locator: input_.locator,
    download_url: input_.downloadUrl,
    issuer: input_.issuer,
    status: input_.status,
    expires_at: input_.expiresAt,
  }!;
}
export function jsonArtifactAccessMetadataToApplicationTransform(
  input_?: any,
): ArtifactAccessMetadata {
  if (!input_) {
    return input_ as any;
  }
  return {
    locator: input_.locator,
    downloadUrl: input_.download_url,
    issuer: input_.issuer,
    status: input_.status,
    expiresAt: input_.expires_at,
  }!;
}
export function jsonRunListResponseToTransportTransform(
  input_?: RunListResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayResultListItemToTransportTransform(input_.items),
  }!;
}
export function jsonRunListResponseToApplicationTransform(
  input_?: any,
): RunListResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    items: jsonArrayResultListItemToApplicationTransform(input_.items),
  }!;
}
export function jsonArrayResultListItemToTransportTransform(
  items_?: Array<ResultListItem> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonResultListItemToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayResultListItemToApplicationTransform(
  items_?: any,
): Array<ResultListItem> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonResultListItemToApplicationTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonPublicMatchListResponseToTransportTransform(
  input_?: PublicMatchListResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    pagination: jsonPublicMatchPaginationToTransportTransform(
      input_.pagination,
    ),
    available_ruleset_versions: jsonArrayStringToTransportTransform(
      input_.availableRulesetVersions,
    ),
    items: jsonArrayPublicMatchToTransportTransform(input_.items),
  }!;
}
export function jsonPublicMatchListResponseToApplicationTransform(
  input_?: any,
): PublicMatchListResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    pagination: jsonPublicMatchPaginationToApplicationTransform(
      input_.pagination,
    ),
    availableRulesetVersions: jsonArrayStringToApplicationTransform(
      input_.available_ruleset_versions,
    ),
    items: jsonArrayPublicMatchToApplicationTransform(input_.items),
  }!;
}
export function jsonPublicMatchPaginationToTransportTransform(
  input_?: PublicMatchPagination | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    page: input_.page,
    limit: input_.limit,
    total: input_.total,
    total_pages: input_.totalPages,
  }!;
}
export function jsonPublicMatchPaginationToApplicationTransform(
  input_?: any,
): PublicMatchPagination {
  if (!input_) {
    return input_ as any;
  }
  return {
    page: input_.page,
    limit: input_.limit,
    total: input_.total,
    totalPages: input_.total_pages,
  }!;
}
export function jsonArrayPublicMatchToTransportTransform(
  items_?: Array<PublicMatch> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonPublicMatchToTransportTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayPublicMatchToApplicationTransform(
  items_?: any,
): Array<PublicMatch> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonPublicMatchToApplicationTransform(item as any);
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonPublicMatchToTransportTransform(
  input_?: PublicMatch | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    match_id: input_.matchId,
    selected_run_id: input_.selectedRunId,
    game: jsonGameMetadataToTransportTransform(input_.game),
    lifecycle_state: input_.lifecycleState,
    participants: jsonArrayPublicParticipantToTransportTransform(
      input_.participants,
    ),
    completed_at: dateRfc3339Serializer(input_.completedAt),
  }!;
}
export function jsonPublicMatchToApplicationTransform(
  input_?: any,
): PublicMatch {
  if (!input_) {
    return input_ as any;
  }
  return {
    matchId: input_.match_id,
    selectedRunId: input_.selected_run_id,
    game: jsonGameMetadataToApplicationTransform(input_.game),
    lifecycleState: input_.lifecycle_state,
    participants: jsonArrayPublicParticipantToApplicationTransform(
      input_.participants,
    ),
    completedAt: dateDeserializer(input_.completed_at)!,
  }!;
}
export function jsonArrayPublicParticipantToTransportTransform(
  items_?: Array<PublicParticipant> | null,
): any {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonPublicParticipantToTransportTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonArrayPublicParticipantToApplicationTransform(
  items_?: any,
): Array<PublicParticipant> {
  if (!items_) {
    return items_ as any;
  }
  const _transformedArray = [];

  for (const item of items_ ?? []) {
    const transformedItem = jsonPublicParticipantToApplicationTransform(
      item as any,
    );
    _transformedArray.push(transformedItem);
  }

  return _transformedArray as any;
}
export function jsonPublicParticipantToTransportTransform(
  input_?: PublicParticipant | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    player_id: input_.playerId,
    display_name: input_.displayName,
    ai_submission_id: input_.aiSubmissionId,
  }!;
}
export function jsonPublicParticipantToApplicationTransform(
  input_?: any,
): PublicParticipant {
  if (!input_) {
    return input_ as any;
  }
  return {
    playerId: input_.player_id,
    displayName: input_.display_name,
    aiSubmissionId: input_.ai_submission_id,
  }!;
}
export function jsonPublicMatchDetailToTransportTransform(
  input_?: PublicMatchDetail | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    replay: jsonPublicReplayMetadataToTransportTransform(input_.replay),
    match_id: input_.matchId,
    selected_run_id: input_.selectedRunId,
    game: jsonGameMetadataToTransportTransform(input_.game),
    lifecycle_state: input_.lifecycleState,
    participants: jsonArrayPublicParticipantToTransportTransform(
      input_.participants,
    ),
    completed_at: dateRfc3339Serializer(input_.completedAt),
  }!;
}
export function jsonPublicMatchDetailToApplicationTransform(
  input_?: any,
): PublicMatchDetail {
  if (!input_) {
    return input_ as any;
  }
  return {
    replay: jsonPublicReplayMetadataToApplicationTransform(input_.replay),
    matchId: input_.match_id,
    selectedRunId: input_.selected_run_id,
    game: jsonGameMetadataToApplicationTransform(input_.game),
    lifecycleState: input_.lifecycle_state,
    participants: jsonArrayPublicParticipantToApplicationTransform(
      input_.participants,
    ),
    completedAt: dateDeserializer(input_.completed_at)!,
  }!;
}
export function jsonPublicReplayMetadataToTransportTransform(
  input_?: PublicReplayMetadata | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    availability: input_.availability,
    format: input_.format,
    version: input_.version,
    size_bytes: input_.sizeBytes,
    digest: input_.digest,
  }!;
}
export function jsonPublicReplayMetadataToApplicationTransform(
  input_?: any,
): PublicReplayMetadata {
  if (!input_) {
    return input_ as any;
  }
  return {
    availability: input_.availability,
    format: input_.format,
    version: input_.version,
    sizeBytes: input_.size_bytes,
    digest: input_.digest,
  }!;
}
export function jsonPublicStateResponseToTransportTransform(
  input_?: PublicStateResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    availability: input_.availability,
    state_version: input_.stateVersion,
    turn: input_.turn,
    public_state: input_.publicState,
    retry_after_ms: input_.retryAfterMs,
    match_id: input_.matchId,
    selected_run_id: input_.selectedRunId,
    game: jsonGameMetadataToTransportTransform(input_.game),
    lifecycle_state: input_.lifecycleState,
    participants: jsonArrayPublicParticipantToTransportTransform(
      input_.participants,
    ),
    completed_at: dateRfc3339Serializer(input_.completedAt),
  }!;
}
export function jsonPublicStateResponseToApplicationTransform(
  input_?: any,
): PublicStateResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    availability: input_.availability,
    stateVersion: input_.state_version,
    turn: input_.turn,
    publicState: input_.public_state,
    retryAfterMs: input_.retry_after_ms,
    matchId: input_.match_id,
    selectedRunId: input_.selected_run_id,
    game: jsonGameMetadataToApplicationTransform(input_.game),
    lifecycleState: input_.lifecycle_state,
    participants: jsonArrayPublicParticipantToApplicationTransform(
      input_.participants,
    ),
    completedAt: dateDeserializer(input_.completed_at)!,
  }!;
}
export function jsonPublicReplayResponseToTransportTransform(
  input_?: PublicReplayResponse | null,
): any {
  if (!input_) {
    return input_ as any;
  }
  return {
    availability: input_.availability,
    format: input_.format,
    version: input_.version,
    payload: input_.payload,
  }!;
}
export function jsonPublicReplayResponseToApplicationTransform(
  input_?: any,
): PublicReplayResponse {
  if (!input_) {
    return input_ as any;
  }
  return {
    availability: input_.availability,
    format: input_.format,
    version: input_.version,
    payload: input_.payload,
  }!;
}
