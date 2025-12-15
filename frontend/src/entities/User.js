/*
* Сущность пользователя. На самом деле я попытаюсь здесь 
* стандартизировать ту информацию о пользователе, которая 
* может мне вообще где бы-то ни было быть полезной.
* 
*
*/

export default function createUser(data={}){
    return {
        id: data.id || null,
        login: data.login || null,
        name: data.name || null,
        avatarUrl: data.avatarUrl || null,
        email: data.email|| null,
        groups: data.groups || null, // group entity should be specified here.
    };
}