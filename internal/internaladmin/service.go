// Package internaladmin não tem equivalente direto num app desktop
// local-first: no Django ele dá a um operador da Nervum visão cross-tenant
// de todas as organizações clientes, o que só faz sentido havendo um backend
// central. Se o produto mantiver uma camada de licenciamento/sync na nuvem,
// este pacote deve virar um cliente para a API central (não um banco local).
// Deixado como placeholder até essa decisão de produto ser tomada (Fase 4).
package internaladmin
