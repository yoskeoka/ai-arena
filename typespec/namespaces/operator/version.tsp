import "@typespec/http";
import "@typespec/rest";

import "../shared.tsp";

using Http;
using Rest;
using Shared;

namespace AiArena.Operator;

@route("/version")
@get
op version(): VersionResponse;
