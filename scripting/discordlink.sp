#pragma semicolon 1

#include <GroupHandler>
#include <json>
#include <morecolorsm>
#include <sourcemod>
#include <SteamWorks>

#define API_URL "https://api.disc-ff.com"
public Plugin myinfo =
{
	name        = "Discord Link",
	author      = "R4G3_BABY",
	description = "Link with discord",
	version     = "1.0.0",
	url         = "https://r4g3baby.com"
};

// char ErrInternalServerError[] = "internal server error";
// char ErrMissingSteamIDField[] = "missing form steamID field";
// char ErrMissingCodeField[]    = "missing form code field";
char ErrSteamAlreadyLinked[] = "steam account already linked";
char ErrNoLinkedDiscord[]    = "user does not have a linked discord account";
char ErrMemberNotInGuild[]   = "could not find guild member";
char ErrInvalidRequestCode[] = "invalid request code or expired";

ConVar cvarToken;

bool useGroupHandler;
int  lastChecked;
bool clientStatus[MAXPLAYERS + 1];

public void OnPluginStart()
{
	cvarToken = CreateConVar("sm_discordlink_token", "default", "Specifies the secret token used for private requests.");

	useGroupHandler = LibraryExists("GroupHandler");
	lastChecked     = GetTime();

	RegConsoleCmd("sm_link", Command_Link, "link discord account");
	RegConsoleCmd("sm_unlink", Command_Unlink, "unlink discord account");

	CreateTimer(20.0, OnCheckForRanksTimer, _, TIMER_REPEAT);
}

public void OnLibraryAdded(const char[] name)
{
	if (strcmp(name, "GroupHandler") == 0)
	{
		useGroupHandler = true;
	}
}

public void OnLibraryRemoved(const char[] name)
{
	if (strcmp(name, "GroupHandler") == 0)
	{
		useGroupHandler = false;
	}
}

public void OnClientPutInServer(int client)
{
	clientStatus[client] = false;
}

public void OnClientPostAdminCheck(int client)
{
	char clientSteamID[32];
	if (useGroupHandler && GetClientAuthId(client, AuthId_SteamID64, clientSteamID, sizeof(clientSteamID)))
	{
		char requestUrl[256]; FormatEx(requestUrl, sizeof(requestUrl), "%s/users/steam/%s", API_URL, clientSteamID);

		Handle request = SteamWorks_CreateHTTPRequest(k_EHTTPMethodGET, requestUrl);
		SteamWorks_SetHTTPRequestContextValue(request, GetClientUserId(client));

		if (!request || !SteamWorks_SetHTTPCallbacks(request, OnUserComplete) || !SteamWorks_SendHTTPRequest(request))
		{
			delete request;
		}
	}
}

void OnUserComplete(Handle request, bool failure, bool requestSuccessful, EHTTPStatusCode statusCode, int userID)
{
	if (!failure && requestSuccessful && statusCode == k_EHTTPStatusCode200OK)
	{
		SteamWorks_GetHTTPResponseBodyCallback(request, OnUserResponse, userID);
	}
	else LogError("User request failed, failure: %d, requestSuccessful: %d, statusCode: %d.", failure, requestSuccessful, statusCode);

	delete request;
}

void OnUserResponse(const char[] response, int userID)
{
	int         client = GetClientOfUserId(userID);
	JSON_Object json   = json_decode(response);

	if (json != null)
	{
		if (json.GetBool("ok"))
		{
			JSON_Object data = json.GetObject("data");
			AssignClientRanks(client, view_as<JSON_Array>(data.GetObject("ranks")));
		}
		else
		{
			char error[256]; json.GetString("error", error, sizeof(error));
			if (strcmp(error, ErrNoLinkedDiscord) == 0 || strcmp(error, ErrMemberNotInGuild) == 0) return;
			LogError("User response was not ok, client: %L, error: %s", client, error);
		}
	}
	else LogError("Failed to parse user response, client: %L, response: %s.", client, response);

	json_cleanup_and_delete(json);
}

Action Command_Link(int client, int args)
{
	if (client == 0)
	{
		ReplyToCommand(client, "[Link] Console can't use this command.");
		return Plugin_Handled;
	}

	char clientSteamID[32];
	if (GetClientAuthId(client, AuthId_SteamID64, clientSteamID, sizeof(clientSteamID)))
	{
		if (args >= 1)
		{
			char code[10]; GetCmdArg(1, code, sizeof(code));
			char requestUrl[256]; FormatEx(requestUrl, sizeof(requestUrl), "%s/link/confirm", API_URL);
			char token[256]; GetConVarString(cvarToken, token, sizeof(token));

			Handle request = SteamWorks_CreateHTTPRequest(k_EHTTPMethodPOST, requestUrl);
			SteamWorks_SetHTTPRequestHeaderValue(request, "Token", token);
			SteamWorks_SetHTTPRequestGetOrPostParameter(request, "steamID", clientSteamID);
			SteamWorks_SetHTTPRequestGetOrPostParameter(request, "code", code);
			SteamWorks_SetHTTPRequestContextValue(request, GetClientUserId(client));

			if (!request || !SteamWorks_SetHTTPCallbacks(request, OnLinkConfirmComplete) || !SteamWorks_SendHTTPRequest(request))
			{
				delete request;
			}

			return Plugin_Handled;
		}

		char requestUrl[256]; FormatEx(requestUrl, sizeof(requestUrl), "%s/link/create", API_URL);
		char token[256]; GetConVarString(cvarToken, token, sizeof(token));

		Handle request = SteamWorks_CreateHTTPRequest(k_EHTTPMethodPOST, requestUrl);
		SteamWorks_SetHTTPRequestHeaderValue(request, "Token", token);
		SteamWorks_SetHTTPRequestGetOrPostParameter(request, "steamID", clientSteamID);
		SteamWorks_SetHTTPRequestContextValue(request, GetClientUserId(client));

		if (!request || !SteamWorks_SetHTTPCallbacks(request, OnLinkCreateComplete) || !SteamWorks_SendHTTPRequest(request))
		{
			delete request;
		}
	}

	return Plugin_Handled;
}

void OnLinkConfirmComplete(Handle request, bool failure, bool requestSuccessful, EHTTPStatusCode statusCode, int userID)
{
	if (!failure && requestSuccessful && statusCode == k_EHTTPStatusCode200OK)
	{
		SteamWorks_GetHTTPResponseBodyCallback(request, OnLinkConfirmResponse, userID);
	}
	else
	{
		LogError("Link confirm request failed, failure: %d, requestSuccessful: %d, statusCode: %d.", failure, requestSuccessful, statusCode);
		MC_PrintToChat(GetClientOfUserId(userID), "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Failed to confirm link request, please try again.");
	}

	delete request;
}

void OnLinkConfirmResponse(const char[] response, int userID)
{
	int         client = GetClientOfUserId(userID);
	JSON_Object json   = json_decode(response);

	if (json != null)
	{
		if (json.GetBool("ok"))
		{
			MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#aaaaaa}Your discord account has been linked!");

			JSON_Object data = json.GetObject("data");
			AssignClientRanks(client, view_as<JSON_Array>(data.GetObject("ranks")));
		}
		else
		{
			char error[256]; json.GetString("error", error, sizeof(error));
			if (strcmp(error, ErrInvalidRequestCode) == 0)
			{
				MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}The request code your provided is either invalid or expired.");
			}
			else
			{
				LogError("Link confirm response was not ok, client: %L, error: %s", client, error);
				MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Internal Server Error");
			}
		}
	}
	else
	{
		LogError("Failed to parse link confirm response, client: %L, response: %s.", client, response);
		MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Failed to parse server response.");
	}

	json_cleanup_and_delete(json);
}

void OnLinkCreateComplete(Handle request, bool failure, bool requestSuccessful, EHTTPStatusCode statusCode, int userID)
{
	if (!failure && requestSuccessful && statusCode == k_EHTTPStatusCode200OK)
	{
		SteamWorks_GetHTTPResponseBodyCallback(request, OnLinkCreateResponse, userID);
	}
	else
	{
		LogError("Link create request failed, failure: %d, requestSuccessful: %d, statusCode: %d.", failure, requestSuccessful, statusCode);
		MC_PrintToChat(GetClientOfUserId(userID), "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Failed to request a new code, please try again.");
	}

	delete request;
}

void OnLinkCreateResponse(const char[] response, int userID)
{
	int         client = GetClientOfUserId(userID);
	JSON_Object json   = json_decode(response);

	if (json != null)
	{
		if (json.GetBool("ok"))
		{
			JSON_Object data = json.GetObject("data");

			char code[10]; data.GetString("code", code, sizeof(code));
			MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#aaaaaa}Join our discord server {#555555}({#5555ff}discord.gg/n8KrxpF{#555555}) {#aaaaaa}and run the following slash command:");
			MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#5555ff}/link code:%s", code);
		}
		else
		{
			char error[256]; json.GetString("error", error, sizeof(error));
			if (strcmp(error, ErrSteamAlreadyLinked) == 0)
			{
				MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}You already have a linked discord account.");
			}
			else
			{
				LogError("Link create response was not ok, client: %L, error: %s", client, error);
				MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Internal Server Error");
			}
		}
	}
	else
	{
		LogError("Failed to parse link create response, client: %L, response: %s.", client, response);
		MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Failed to parse server response.");
	}

	json_cleanup_and_delete(json);
}

Action Command_Unlink(int client, int args)
{
	if (client == 0)
	{
		ReplyToCommand(client, "[Link] Console can't use this command.");
		return Plugin_Handled;
	}

	Menu menu = new Menu(UnlinkMenuHandler, MENU_ACTIONS_ALL);
	menu.SetTitle("You are about to unlink your discord. Continue?");
	menu.ExitBackButton = false;
	menu.AddItem("Continue", "Continue");
	menu.AddItem("Cancel", "Cancel");
	menu.Display(client, MENU_TIME_FOREVER);

	return Plugin_Handled;
}

int UnlinkMenuHandler(Menu menu, MenuAction action, int client, int item)
{
	if (action == MenuAction_Select)
	{
		if (item == 0)
		{
			char clientSteamID[32];
			if (GetClientAuthId(client, AuthId_SteamID64, clientSteamID, sizeof(clientSteamID)))
			{
				char requestUrl[256]; FormatEx(requestUrl, sizeof(requestUrl), "%s/link/remove", API_URL);
				char token[256]; GetConVarString(cvarToken, token, sizeof(token));

				Handle request = SteamWorks_CreateHTTPRequest(k_EHTTPMethodPOST, requestUrl);
				SteamWorks_SetHTTPRequestHeaderValue(request, "Token", token);
				SteamWorks_SetHTTPRequestGetOrPostParameter(request, "steamID", clientSteamID);
				SteamWorks_SetHTTPRequestContextValue(request, GetClientUserId(client));

				if (!request || !SteamWorks_SetHTTPCallbacks(request, OnLinkRemoveComplete) || !SteamWorks_SendHTTPRequest(request))
				{
					delete request;
				}
			}
		}
	}
	else if (action == MenuAction_End)
	{
		delete menu;
	}
}

void OnLinkRemoveComplete(Handle request, bool failure, bool requestSuccessful, EHTTPStatusCode statusCode, int userID)
{
	if (!failure && requestSuccessful && statusCode == k_EHTTPStatusCode200OK)
	{
		SteamWorks_GetHTTPResponseBodyCallback(request, OnLinkRemoveResponse, userID);
	}
	else
	{
		LogError("Link remove request failed, failure: %d, requestSuccessful: %d, statusCode: %d.", failure, requestSuccessful, statusCode);
		MC_PrintToChat(GetClientOfUserId(userID), "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Failed to unlink discord account, please try again.");
	}

	delete request;
}

void OnLinkRemoveResponse(const char[] response, int userID)
{
	int         client = GetClientOfUserId(userID);
	JSON_Object json   = json_decode(response);

	if (json != null)
	{
		if (json.GetBool("ok"))
		{
			MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#aaaaaa}Your discord account has been unlinked.");
			clientStatus[client] = false;

			JSON_Object data = json.GetObject("data");
			UnassignClientRanks(client, view_as<JSON_Array>(data.GetObject("ranks")));
		}
		else
		{
			char error[256]; json.GetString("error", error, sizeof(error));
			if (strcmp(error, ErrNoLinkedDiscord) == 0)
			{
				MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}You don't have a linked discord account.");
			}
			else if (strcmp(error, ErrMemberNotInGuild) == 0)
			{
				MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}You must be on the discord server in order to unlink your account.");
			}
			else
			{
				LogError("Link remove response was not ok, client: %L, error: %s", client, error);
				MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Internal Server Error");
			}
		}
	}
	else
	{
		LogError("Failed to parse link remove response, client: %L, response: %s.", client, response);
		MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#ff5555}Failed to parse server response.");
	}

	json_cleanup_and_delete(json);
}

Action OnCheckForRanksTimer(Handle timer)
{
	char sLastChecked[32]; IntToString(lastChecked, sLastChecked, sizeof(sLastChecked));
	char requestUrl[256]; FormatEx(requestUrl, sizeof(requestUrl), "%s/users/latest", API_URL);

	Handle request = SteamWorks_CreateHTTPRequest(k_EHTTPMethodGET, requestUrl);
	SteamWorks_SetHTTPRequestGetOrPostParameter(request, "after", sLastChecked);

	if (!request || !SteamWorks_SetHTTPCallbacks(request, OnLatestUsersComplete) || !SteamWorks_SendHTTPRequest(request))
	{
		delete request;
	}

	lastChecked = GetTime();

	return Plugin_Continue;
}

void OnLatestUsersComplete(Handle request, bool failure, bool requestSuccessful, EHTTPStatusCode statusCode)
{
	if (!failure && requestSuccessful && statusCode == k_EHTTPStatusCode200OK)
	{
		SteamWorks_GetHTTPResponseBodyCallback(request, OnLatestUsersResponse);
	}
	else LogError("Latest users request failed, failure: %d, requestSuccessful: %d, statusCode: %d.", failure, requestSuccessful, statusCode);

	delete request;
}

void OnLatestUsersResponse(const char[] response)
{
	JSON_Object json = json_decode(response);

	if (json != null)
	{
		if (json.GetBool("ok"))
		{
			JSON_Array users = view_as<JSON_Array>(json.GetObject("data"));
			for (int i = 0; i < users.Length; i += 1)
			{
				JSON_Object user = users.GetObject(i);

				int size       = user.GetSize("steam_id");
				char[] steamID = new char[size];
				user.GetString("steam_id", steamID, size);

				int client = GetClientOfSteamID(steamID);
				if (client > 0 && !clientStatus[client])
				{
					AssignClientRanks(client, view_as<JSON_Array>(user.GetObject("ranks")));
					MC_PrintToChat(client, "{#a020f0}[{#00ffff}Link{#a020f0}] {#aaaaaa}Your discord account has been linked!");
				}
			}
		}
		else
		{
			char error[256]; json.GetString("error", error, sizeof(error));
			LogError("Latest users response was not ok, error: %s", error);
		}
	}
	else LogError("Failed to parse latest users response, response: %s.", response);

	json_cleanup_and_delete(json);
}

void AssignClientRanks(int client, JSON_Array ranks)
{
	if (client <= 0) return;

	if (useGroupHandler)
	{
		for (int i = 0; i < ranks.Length; i += 1)
		{
			int size    = ranks.GetSize(i);
			char[] rank = new char[size];
			ranks.GetString(i, rank, size);

			GroupHandler_Assign(client, rank);
		}

		clientStatus[client] = true;
	}
}

void UnassignClientRanks(int client, JSON_Array ranks)
{
	if (client <= 0) return;

	if (useGroupHandler)
	{
		for (int i = 0; i < ranks.Length; i += 1)
		{
			int size    = ranks.GetSize(i);
			char[] rank = new char[size];
			ranks.GetString(i, rank, size);

			GroupHandler_Unassign(client, rank);
		}

		clientStatus[client] = true;
	}
}

int GetClientOfSteamID(const char[] steamID)
{
	for (int client = 1; client <= MaxClients; client++)
	{
		if (IsClientInGame(client) && !IsFakeClient(client))
		{
			char clientSteamID[32];
			if (GetClientAuthId(client, AuthId_SteamID64, clientSteamID, sizeof(clientSteamID)) && strcmp(steamID, clientSteamID) == 0) return client;
		}
	}
	return 0;
}
