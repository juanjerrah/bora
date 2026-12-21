import createClient, { type Client } from 'openapi-fetch';

import type { components, paths } from './schema';

export type { components, paths };
export type Liveness = components['schemas']['Liveness'];
export type Readiness = components['schemas']['Readiness'];
export type Problem = components['schemas']['Problem'];
export type Session = components['schemas']['Session'];
export type User = components['schemas']['User'];
export type Interest = components['schemas']['Interest'];
export type Locale = components['schemas']['Locale'];
export type FieldSource = components['schemas']['FieldSource'];
export type Destination = components['schemas']['Destination'];
export type DestinationDetail = components['schemas']['DestinationDetail'];
export type Home = components['schemas']['Home'];
export type Country = components['schemas']['Country'];
export type Photo = components['schemas']['Photo'];
export type Place = components['schemas']['Place'];
export type PlaceDetail = components['schemas']['PlaceDetail'];
export type NearbyPlace = components['schemas']['NearbyPlace'];
export type BestTime = components['schemas']['BestTime'];
export type Deck = components['schemas']['Deck'];
export type DeckLoading = components['schemas']['DeckLoading'];
export type SwipeDecision = components['schemas']['SwipeDecision'];
export type Itinerary = components['schemas']['Itinerary'];
export type ItineraryItem = components['schemas']['ItineraryItem'];
export type ItineraryMove = components['schemas']['ItineraryMove'];
export type ItinerarySummary = components['schemas']['ItinerarySummary'];
export type DayPeriod = components['schemas']['DayPeriod'];
export type FreeTime = components['schemas']['FreeTime'];
export type Trip = components['schemas']['Trip'];
export type TripChange = components['schemas']['TripChange'];
export type Analysis = components['schemas']['Analysis'];
export type AnalysisItem = components['schemas']['AnalysisItem'];
export type PlanStop = components['schemas']['PlanStop'];
export type Explore = components['schemas']['Explore'];
export type WorldRegion = components['schemas']['WorldRegion'];
export type AdminDestination = components['schemas']['AdminDestination'];
export type DestinationEdit = components['schemas']['DestinationEdit'];
export type AdminPlace = components['schemas']['AdminPlace'];
export type PlaceEdit = components['schemas']['PlaceEdit'];
export type IngestJob = components['schemas']['IngestJob'];
export type LocalizedText = components['schemas']['LocalizedText'];
export type ReviewStatus = components['schemas']['ReviewStatus'];
export type UserPhoto = components['schemas']['UserPhoto'];
export type Review = components['schemas']['Review'];
export type ReviewTag = components['schemas']['ReviewTag'];
export type ReviewDraft = components['schemas']['ReviewDraft'];
export type ReviewPage = components['schemas']['ReviewPage'];
export type ReviewSummary = components['schemas']['ReviewSummary'];
export type ReportReason = components['schemas']['ReportReason'];
export type QueuedReview = components['schemas']['QueuedReview'];
export type Rewards = components['schemas']['Rewards'];
export type Badge = components['schemas']['Badge'];

export type BoraClient = Client<paths>;

/** Cria o cliente tipado da API do Bora (gerado do OpenAPI em services/api/openapi). */
export function createBoraClient(baseUrl: string, init?: { headers?: Record<string, string> }): BoraClient {
  return createClient<paths>({ baseUrl, headers: init?.headers });
}
